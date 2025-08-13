// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cross_over

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/u-root/u-root/pkg/mount/gpt"

	"google.golang.org/protobuf/types/known/anypb"

	"go.chromium.org/chromiumos/config/go/test/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
)

const (
	imagePath    = "/var/cache/al.bin"
	fastbootFile = "/var/cache/fastboot"
)

type FastbootFlashState struct {
	params *CrossOverParameters
}

func NewFastbootFlashState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootFlashState{
		params: params,
	}
}

func decodeUTF16(b [72]byte) string {
	u16s := make([]uint16, len(b)/2)
	for i := range len(b) / 2 {
		u16s[i] = uint16(b[2*i]) + (uint16(b[2*i+1]) << 8)
	}
	end := 0
	for end < len(u16s) && u16s[end] != 0 {
		end++
	}
	return string(utf16.Decode(u16s[:end]))
}

func extractPartitions(log *log.Logger, outputDir string) error {
	log.Printf("Parsing partition table from '%s'", imagePath)

	file, err := os.Open(imagePath)
	if err != nil {
		err = fmt.Errorf("failed to open disk image")
		return err
	}
	defer file.Close()

	// Read GPT partition file
	table, err := gpt.New(file)
	if err != nil {
		err = fmt.Errorf("failed to read gpt partition table")
		return err
	}
	log.Println("Successfully read GPT")

	// Create map of partition names to partitions
	partitionMap := make(map[string]gpt.Part)
	for _, p := range table.Primary.Parts {
		name := decodeUTF16(p.Name)
		if name == "" {
			continue
		}
		partitionMap[name] = p
	}

	// Define target partitions to extract
	partitionsToExtract := []string{
		"boot_a",
		"vbmeta_a",
		"init_boot_a",
		"vendor_boot_a",
		"pvmfw_a",
		"super",
	}

	for _, partName := range partitionsToExtract {
		partition, ok := partitionMap[partName]
		if !ok {
			err = fmt.Errorf("partition with name '%s' not found in image", partName)
			return err
		}

		imgName := strings.TrimSuffix(partName, "_a") + ".img"
		destinationPath := filepath.Join(outputDir, imgName)
		log.Printf("Extracting partition '%s' to '%s'", partName, destinationPath)

		// Create a section reader for the partition
		offset := int64(partition.FirstLBA) * gpt.BlockSize
		size := int64(partition.LastLBA-partition.FirstLBA+1) * gpt.BlockSize
		partitionReader := io.NewSectionReader(file, offset, size)

		// Stream the data from the partition into a new .img file
		destFile, err := os.Create(destinationPath)
		if err != nil {
			err = fmt.Errorf("failed to create destination for %s", imgName)
			return err
		}
		defer destFile.Close()

		if _, err := io.Copy(destFile, partitionReader); err != nil {
			err = fmt.Errorf("failed to copy content for partition %s", partName)
			return err
		}
	}

	// Print out sizes of extracted image files
	for _, partName := range partitionsToExtract {
		imgName := strings.TrimSuffix(partName, "_a") + ".img"
		imgPath := filepath.Join(workingDir, imgName)
		stat, err := os.Stat(imgPath)
		if err != nil {
			log.Printf("Could not stat file %s: %v", imgPath, err)
		}
		log.Printf("File Name: %s | Size: %.2fMB", stat.Name(), float64(stat.Size())/bytesInMegabyte)
	}

	log.Println("All required partitions extracted successfully")
	return nil
}

func (s FastbootFlashState) flashPartitions(log *log.Logger, dutIP string) error {
	log.Println("testing fastboot getvar command")

	targetDevice := fmt.Sprintf("tcp:%s:5554", dutIP)

	// Use Python script to retrieve fastboot ELF file
	urlScript := fmt.Sprintf("import urllib.request; urllib.request.urlretrieve('http://caching-service:8082/download/chromeos-throw-away-bucket/terencezeng/fastboot1', '%s')", fastbootFile)
	Cmd := exec.Command("python3", "-c", urlScript)
	if _, err := Cmd.CombinedOutput(); err != nil {
		err = fmt.Errorf("failed to retrieve fastboot executable from throwaway bucket: %w", err)
		return err
	} else {
		log.Printf("successfully retrieved fastboot executable from throwaway bucket")
	}

	if err := os.Chmod(fastbootFile, 0755); err != nil {
		err = fmt.Errorf("failed to modify permissions for %s: %w", fastbootFile, err)
		return err
	} else {
		log.Printf("successfully modified permissions for %s", fastbootFile)
	}

	Cmd = exec.Command(fastbootFile, "-s", targetDevice, "getvar", "all")
	if output, err := Cmd.CombinedOutput(); err != nil {
		err = fmt.Errorf("fastboot getvar command failed: %w", err)
		return err
	} else {
		log.Println(string(output))
	}

	Cmd = exec.Command(fastbootFile, "-s", targetDevice, "set_active", "a")
	if output, err := Cmd.CombinedOutput(); err != nil {
		err = fmt.Errorf("fastboot set_active command failed: %w", err)
		return err
	} else {
		log.Println(string(output))
	}

	partitionsToFlash := []string{
		"boot",
		"vbmeta",
		"init_boot",
		"vendor_boot",
		"pvmfw",
		"super",
	}

	for _, partName := range partitionsToFlash {
		log.Printf("flashing partition: %s", partName)

		imgName := partName + ".img"
		imgPath := filepath.Join(workingDir, imgName)
		if partName == "super" {
			Cmd = exec.Command(fastbootFile, "-s", targetDevice, "-S", "16M", "flash", partName, imgPath)
		} else {
			Cmd = exec.Command(fastbootFile, "-s", targetDevice, "flash", partName, imgPath)
		}
		if output, err := Cmd.CombinedOutput(); err != nil {
			err = fmt.Errorf("failed to flash partition %s: %w", partName, err)
			return err
		} else {
			log.Println(string(output))
			log.Printf("successfully flashed partition %s", partName)
		}
	}

	return nil
}

func (s FastbootFlashState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Printf("Executing %s", s.Name())

	// Convert individual partitions into images
	if err := extractPartitions(log, workingDir); err != nil {
		err := fmt.Errorf("failed to extract partitions: %w", err)
		log.Println(err.Error())
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_PROVISIONING_FAILED, err
	}
	log.Println("successfully extracted partitions")

	// Use fastboot commands to flash device
	dutIP := s.params.Dut.GetChromeos().GetSsh().GetAddress()
	if err := s.flashPartitions(log, dutIP); err != nil {
		err := fmt.Errorf("failed to flash partitions: %w", err)
		log.Println(err.Error())
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_PROVISIONING_FAILED, err
	}
	log.Println("successfully flashed all partitions")

	if err := callServodRetry(ctx, log, "power_state", "reset", s.params); err != nil {
		log.Println("Error while resetting via servo")
	}

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootFlashState) Next() commonutils.ServiceState {
	return NewValidateState(s.params)
}

func (s FastbootFlashState) Name() string {
	return "Fastboot Flash State"
}

func (s FastbootFlashState) Retry() bool {
	return false
}
