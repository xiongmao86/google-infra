// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"
)

func TestIsKnownScheme(t *testing.T) {
	t.Parallel()

	ftt.Run("isKnownScheme", t, func(t *ftt.Test) {
		t.Run("known schemes", func(t *ftt.Test) {
			assert.Loosely(t, isKnownScheme(gtestScheme), should.BeTrue)
			assert.Loosely(t, isKnownScheme(pyunitScheme), should.BeTrue)
			assert.Loosely(t, isKnownScheme(deqpScheme), should.BeTrue)
			assert.Loosely(t, isKnownScheme(xctestScheme), should.BeTrue)
			assert.Loosely(t, isKnownScheme(flatScheme), should.BeTrue)
			assert.Loosely(t, isKnownScheme(singleScheme), should.BeTrue)
		})

		t.Run("unknown scheme", func(t *ftt.Test) {
			assert.Loosely(t, isKnownScheme("unknown"), should.BeFalse)
			assert.Loosely(t, isKnownScheme(""), should.BeFalse)
		})
	})
}

func TestParseTestIDAsScheme(t *testing.T) {
	t.Parallel()

	ftt.Run("parseTestIDAsScheme", t, func(t *ftt.Test) {
		t.Run("gtest scheme", func(t *ftt.Test) {
			t.Run("non-parameterised", func(t *ftt.Test) {
				testID := "FooTest.BarTest"
				expected := &sinkpb.TestIdentifier{
					FineName:           "FooTest",
					CaseNameComponents: []string{"BarTest"},
				}
				actual, err := parseTestIDAsScheme(testID, gtestScheme)
				assert.NoErr(t, err)
				assert.Loosely(t, actual, should.Match(expected))
			})
			t.Run("type-parameterised", func(t *ftt.Test) {
				testID := "MyInstantiation/FooTest/1.DoesBar"
				expected := &sinkpb.TestIdentifier{
					FineName:           "FooTest",
					CaseNameComponents: []string{"DoesBar/MyInstantiation.1"},
				}
				actual, err := parseTestIDAsScheme(testID, gtestScheme)
				assert.NoErr(t, err)
				assert.Loosely(t, actual, should.Match(expected))
			})
			t.Run("value-parameterised", func(t *ftt.Test) {
				testID := "MyInstantiation/FooTest.DoesBar/1"
				expected := &sinkpb.TestIdentifier{
					FineName:           "FooTest",
					CaseNameComponents: []string{"DoesBar/MyInstantiation.1"},
				}
				actual, err := parseTestIDAsScheme(testID, gtestScheme)
				assert.NoErr(t, err)
				assert.Loosely(t, actual, should.Match(expected))
			})
		})

		t.Run("deqp scheme", func(t *ftt.Test) {
			t.Run("normal ID", func(t *ftt.Test) {
				testID := "dEQP-GLES3.functional.shaders.operator.binary_operator"
				expected := &sinkpb.TestIdentifier{
					CoarseName:         "dEQP-GLES3.functional.shaders",
					FineName:           "operator",
					CaseNameComponents: []string{"binary_operator"},
				}
				actual, err := parseTestIDAsScheme(testID, deqpScheme)
				assert.NoErr(t, err)
				assert.Loosely(t, actual, should.Match(expected))
			})
			t.Run("only two parts", func(t *ftt.Test) {
				testID := "TestArtifactsFakeTest-info.vendor"
				expected := &sinkpb.TestIdentifier{
					CoarseName:         "TestArtifactsFakeTest-info",
					FineName:           "-",
					CaseNameComponents: []string{"vendor"},
				}
				actual, err := parseTestIDAsScheme(testID, deqpScheme)
				assert.NoErr(t, err)
				assert.Loosely(t, actual, should.Match(expected))
			})
			t.Run("invalid", func(t *ftt.Test) {
				testID := "dEQP-GLES3"
				_, err := parseTestIDAsScheme(testID, deqpScheme)
				assert.Loosely(t, err, should.ErrLike("dEQP test ID \"dEQP-GLES3\" does not match expected format (excepted at least a '.')"))
			})
		})

		t.Run("pyunit scheme", func(t *ftt.Test) {
			t.Run("valid", func(t *ftt.Test) {
				testID := "path.to.my.test_package.GenerateCodeCacheTest.testGenerateCodeCacheModuleBasic"
				expected := &sinkpb.TestIdentifier{
					CoarseName:         "path.to.my.test_package",
					FineName:           "GenerateCodeCacheTest",
					CaseNameComponents: []string{"testGenerateCodeCacheModuleBasic"},
				}
				actual, err := parseTestIDAsScheme(testID, pyunitScheme)
				assert.NoErr(t, err)
				assert.Loosely(t, actual, should.Match(expected))
			})
			t.Run("invalid", func(t *ftt.Test) {
				testID := "test_package.GenerateCodeCacheTest"
				_, err := parseTestIDAsScheme(testID, pyunitScheme)
				assert.Loosely(t, err, should.ErrLike("python unit test ID \"test_package.GenerateCodeCacheTest\" does not match expected format"))
			})
		})

		t.Run("xctest scheme", func(t *ftt.Test) {
			t.Run("valid", func(t *ftt.Test) {
				testID := "ToolbarTestCase/testToolbarOmniboxTyping"
				expected := &sinkpb.TestIdentifier{
					FineName:           "ToolbarTestCase",
					CaseNameComponents: []string{"testToolbarOmniboxTyping"},
				}
				actual, err := parseTestIDAsScheme(testID, xctestScheme)
				assert.NoErr(t, err)
				assert.Loosely(t, actual, should.Match(expected))
			})
			t.Run("invalid", func(t *ftt.Test) {
				testID := "ToolbarTestCase/A/testToolbarOmniboxTyping"
				_, err := parseTestIDAsScheme(testID, xctestScheme)
				assert.Loosely(t, err, should.ErrLike("xctext test ID \"ToolbarTestCase/A/testToolbarOmniboxTyping\" does not match expected format"))
			})
		})

		t.Run("flat scheme", func(t *ftt.Test) {
			testID := "some/random/test/id"
			expected := &sinkpb.TestIdentifier{
				CaseNameComponents: []string{"some/random/test/id"},
			}
			actual, err := parseTestIDAsScheme(testID, flatScheme)
			assert.NoErr(t, err)
			assert.Loosely(t, actual, should.Match(expected))
		})

		t.Run("single scheme", func(t *ftt.Test) {
			testID := "any_test_id_will_do"
			expected := &sinkpb.TestIdentifier{
				CaseNameComponents: []string{"*fixture"},
			}
			actual, err := parseTestIDAsScheme(testID, singleScheme)
			assert.NoErr(t, err)
			assert.Loosely(t, actual, should.Match(expected))
		})

		t.Run("unknown scheme", func(t *ftt.Test) {
			testID := "some_test_id"
			_, err := parseTestIDAsScheme(testID, "unknown")
			assert.Loosely(t, err, should.ErrLike("unknown ResultDB scheme"))
		})
	})
}
