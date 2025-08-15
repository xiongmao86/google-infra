// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"go.chromium.org/luci/lucictx"
	"go.chromium.org/luci/luciexe/build"

	"go.chromium.org/infra/experimental/golangbuild/golangbuildpb"
)

// CIPD dependencies for non-coordinator mode builds.
//
// N.B. We assume a few tools are already available on the machine we're
// running on. Namely:
// - For non-Windows, a C/C++ toolchain
const cipdBuildDeps = `
@Subdir bin
infra/tools/result_adapter/${platform} latest

@Subdir
infra/3pp/tools/git/${platform} version:2@2.39.2.chromium.11

@Subdir cc/${os=windows}
golang/third_party/llvm-mingw-msvcrt/${platform} latest
`

// CIPD tool dependencies only. Used for coordinator builds.
//
// Note: This list is short because most of the CIPD tool dependencies
// are provided to us by the parent process placing pinned versions in
// PATH.
const cipdToolDeps = ""

// CIPD dependency for Xcode.
const cipdXcodeDep = `
@Subdir
infra/tools/mac_toolchain/${platform} latest
`

// installTools installs tools.
func installTools(ctx context.Context, inputs *golangbuildpb.Inputs, experiments map[string]struct{}) (_ toolsValue, err error) {
	step, ctx := build.StartStep(ctx, "install tools")
	defer endInfraStep(step, &err) // Any failure in this function is an infrastructure failure.

	var resolved = make(map[string]string) // Map key is tool name, like "bb", and map value is its absolute path, including ".exe" suffix on Windows.

	// Resolve well-known LUCI tool dependencies.
	for _, tool := range [...]string{
		"bb",
		"rdb",
		"cas",
	} {
		path, err := exec.LookPath(tool)
		if err != nil {
			// During LUCI builds, these tools should already be provided
			// in the environment by the parent process. Their exact versions
			// are selected to maximize stability. See go.dev/issue/75004.
			//
			// During development, these tools are likely to be in PATH because
			// depot tools includes them, and golangbuild developers use that.
			//
			// So for now give a clear error message if they're missing. If we find
			// a good reason to add a fallback, we can consider falling back to
			// fetching them from CIPD as done previously:
			//
			//	@Subdir bin
			//	infra/tools/bb/${platform} latest
			//	infra/tools/rdb/${platform} latest
			//	infra/tools/luci/cas/${platform} latest
			return toolsValue{}, fmt.Errorf("golangbuild needs %s in $PATH (during local development, this is typically provided by installing depot tools; see https://go.googlesource.com/build/+/refs/heads/luci-config/README for install instructions): %w", tool, err)
		}
		resolved[tool] = path
	}

	// Construct the CIPD ensure file.
	var cipdDeps string
	gotXcode := false

	switch inputs.GetMode() {
	case golangbuildpb.Mode_MODE_COORDINATOR:
		cipdDeps = cipdToolDeps
	case golangbuildpb.Mode_MODE_ALL, golangbuildpb.Mode_MODE_BUILD, golangbuildpb.Mode_MODE_TEST, golangbuildpb.Mode_MODE_PERF:
		// Don't install git from CIPD on less-common platforms. We'll get it from the external OS as needed.
		if _, bestEffortPlatform := experiments["luci.best_effort_platform"]; !bestEffortPlatform {
			cipdDeps = cipdBuildDeps
		}

		cipdDeps += cipdToolDeps + fmt.Sprintf(`
@Subdir go_bootstrap
golang/bootstrap-go/${platform} %v
`, inputs.BootstrapVersion)
		if inputs.XcodeVersion != "" {
			gotXcode = true
			cipdDeps += cipdXcodeDep
		}
		if inputs.ClangVersion != "" {
			cipdDeps += fmt.Sprintf(`
@Subdir clang
golang/third_party/clang/${platform} version:%s
`, inputs.ClangVersion)
		}
	}
	// Append build-only dependencies.
	switch inputs.GetMode() {
	case golangbuildpb.Mode_MODE_ALL, golangbuildpb.Mode_MODE_BUILD, golangbuildpb.Mode_MODE_PERF:
		if extraBuild := inputs.GetToolsExtraBuild(); extraBuild != "" {
			cipdDeps += "\n" + extraBuild
		}
	}
	// Append test-only dependencies.
	switch inputs.GetMode() {
	case golangbuildpb.Mode_MODE_ALL, golangbuildpb.Mode_MODE_TEST, golangbuildpb.Mode_MODE_PERF:
		const wasmRuntimeDep = `
@Subdir %[1]s
infra/3pp/tools/%[1]s/${platform} version:%[2]s
`
		if v := inputs.NodeVersion; v != "" {
			cipdDeps += fmt.Sprintf(wasmRuntimeDep, "nodejs", v)
		}
		if v := inputs.WasmtimeVersion; v != "" {
			cipdDeps += fmt.Sprintf(wasmRuntimeDep, "wasmtime", v)
		}
		if v := inputs.WazeroVersion; v != "" {
			cipdDeps += fmt.Sprintf(wasmRuntimeDep, "wazero", v)
		}

		if extraTest := inputs.GetToolsExtraTest(); extraTest != "" {
			cipdDeps += "\n" + extraTest
		}
	}
	// Append perf-only dependencies.
	if inputs.GetMode() == golangbuildpb.Mode_MODE_PERF {
		cipdDeps += `
@Subdir bin
golang/benchstat/${platform} latest
`
	}

	if _, err := io.WriteString(step.Log("ensure file"), cipdDeps); err != nil {
		return toolsValue{}, err
	}

	// Store in the named cache specified in Inputs. This is shared across
	// builder types, allowing reuse across builds if the dependencies
	// versions are the same.
	luciExe := lucictx.GetLUCIExe(ctx)
	if luciExe == nil {
		return toolsValue{}, fmt.Errorf("missing LUCI_CONTEXT")
	}

	cache := inputs.ToolsCache
	if cache == "" {
		return toolsValue{}, fmt.Errorf("inputs missing ToolsCache: %+v", inputs)
	}
	if !filepath.IsLocal(cache) {
		return toolsValue{}, fmt.Errorf("ToolsCache %q must be relative", cache)
	}

	toolsRoot := filepath.Join(luciExe.GetCacheDir(), cache)

	if _, err := io.WriteString(step.Log("tools root"), toolsRoot); err != nil {
		return toolsValue{}, err
	}

	// Install packages.
	cmd := exec.CommandContext(ctx, "cipd", "ensure",
		"-root", toolsRoot, "-ensure-file", "-", "-log-level=debug")
	cmd.Stdin = strings.NewReader(cipdDeps)
	if err := cmdStepRun(ctx, "cipd ensure", cmd, true); err != nil {
		return toolsValue{}, err
	}

	// Set up Xcode.
	// See https://source.corp.google.com/h/chromium/infra/infra/+/main:go/src/infra/cmd/mac_toolchain/README.md and
	// https://chromium.googlesource.com/chromium/tools/depot_tools/+/HEAD/recipes/recipe_modules/osx_sdk/api.py
	if gotXcode {
		xcodeInstall := exec.CommandContext(ctx, filepath.Join(toolsRoot, "mac_toolchain"), "install", "-xcode-version", inputs.XcodeVersion, "-output-dir", filepath.Join(toolsRoot, inputs.XcodeVersion, "Xcode.app"))
		if err := cmdStepRun(ctx, "install Xcode "+inputs.XcodeVersion, xcodeInstall, true); err != nil {
			return toolsValue{}, err
		}
		xcodeSelect := exec.CommandContext(ctx, "sudo", "xcode-select", "--switch", filepath.Join(toolsRoot, inputs.XcodeVersion, "Xcode.app"))
		if err := cmdStepRun(ctx, "select Xcode "+inputs.XcodeVersion, xcodeSelect, true); err != nil {
			return toolsValue{}, err
		}
	}

	return toolsValue{
		Root:     toolsRoot,
		Resolved: resolved,
	}, nil
}

func withTools(ctx context.Context, tools toolsValue) context.Context {
	return context.WithValue(ctx, toolsKey{}, tools)
}

type toolsKey struct{}
type toolsValue struct {
	// Root is the root directory for tools installed by golangbuild itself.
	Root string

	// Resolved is a map of tool names resolved to their corresponding absolute paths.
	// The path includes ".exe" suffix on Windows.
	//
	// This is used for well-known LUCI dependencies like "bb", "rdb", "cas".
	Resolved map[string]string
}

func toolsRoot(ctx context.Context) string {
	return ctx.Value(toolsKey{}).(toolsValue).Root
}

func toolPath(ctx context.Context, tool string) string {
	tools := ctx.Value(toolsKey{}).(toolsValue)
	if path, ok := tools.Resolved[tool]; ok {
		return path
	}
	var ext string
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	return filepath.Join(tools.Root, "bin", tool+ext)
}

func toolCmd(ctx context.Context, tool string, args ...string) *exec.Cmd {
	return command(ctx, toolPath(ctx, tool), args...)
}
