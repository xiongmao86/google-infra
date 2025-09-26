// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"cloud.google.com/go/storage"
	"gotest.tools/assert"

	"go.chromium.org/chromiumos/config/go/test/api"
)

// mockObject is a manual mock for the Object interface.
type mockObject struct {
	attrs *storage.ObjectAttrs
	err   error
}

func (m *mockObject) Attrs(ctx context.Context) (*storage.ObjectAttrs, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.attrs == nil {
		return nil, storage.ErrObjectNotExist
	}
	return m.attrs, nil
}

// mockObjectIterator is a manual mock for the ObjectIterator interface.
type mockObjectIterator struct {
	attrs []*storage.ObjectAttrs
	err   error
	idx   int
}

func (m *mockObjectIterator) Next() (*storage.ObjectAttrs, error) {
	if m.idx < len(m.attrs) {
		attr := m.attrs[m.idx]
		m.idx++
		return attr, nil
	}
	if m.err != nil {
		return nil, m.err
	}
	return nil, io.EOF
}

// mockBucket is a manual mock for the Bucket interface.
type mockBucket struct {
	objectToReturn   Object
	iteratorToReturn ObjectIterator
}

func (m *mockBucket) Object(name string) Object {
	return m.objectToReturn
}

func (m *mockBucket) Objects(ctx context.Context, q *storage.Query) ObjectIterator {
	return m.iteratorToReturn
}

func TestDefaultSubdirFilter(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name            string
		subdirPrefix    string
		objectExists    bool
		objectExistsErr error
		want            bool
		wantErr         bool
	}{
		{
			name:         "cros prefix and g3_mobly_finished exists",
			subdirPrefix: "cros-test-123",
			objectExists: true,
			want:         true,
		},
		{
			name:         "cros prefix and g3_mobly_finished does not exist",
			subdirPrefix: "cros-test-456",
			objectExists: false,
			want:         false,
		},
		{
			name:         "non-cros prefix",
			subdirPrefix: "other-test-789",
			want:         false,
		},
		{
			name:            "ObjectExists returns an error",
			subdirPrefix:    "cros-test-error",
			objectExistsErr: errors.New("some storage error"),
			want:            false,
			wantErr:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mockObj Object
			if strings.HasPrefix(tt.subdirPrefix, "cros") {
				if tt.objectExists {
					mockObj = &mockObject{attrs: &storage.ObjectAttrs{}}
				} else {
					mockObj = &mockObject{err: tt.objectExistsErr}
				}
			}

			mockBucket := &mockBucket{objectToReturn: mockObj}

			got, err := DefaultSubdirFilter(ctx, mockBucket, tt.subdirPrefix)
			if (err != nil) != tt.wantErr {
				t.Errorf("DefaultSubdirFilter() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("DefaultSubdirFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFindNewestDirInGcsBucket(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name        string
		prefixes    []string
		filterFunc  SubdirFilterFunc
		expectedDir string
		expectErr   bool
		iteratorErr error
	}{
		{
			name:        "successfully finds newest directory",
			prefixes:    []string{"cros-1/", "cros-3/", "cros-2/"},
			filterFunc:  func(ctx context.Context, bucket Bucket, subdirPrefix string) (bool, error) { return true, nil },
			expectedDir: "cros-3/",
			expectErr:   false,
		},
		{
			name:       "no directories match filter",
			prefixes:   []string{"cros-1/", "cros-3/", "cros-2/"},
			filterFunc: func(ctx context.Context, bucket Bucket, subdirPrefix string) (bool, error) { return false, nil },
			expectErr:  true,
		},
		{
			name:        "iterator returns an error during iteration",
			prefixes:    []string{"cros-1/"},
			filterFunc:  func(ctx context.Context, bucket Bucket, subdirPrefix string) (bool, error) { return true, nil },
			iteratorErr: errors.New("GCS error"),
			expectErr:   true,
		},
		{
			name:     "filter function returns an error",
			prefixes: []string{"cros-1/"},
			filterFunc: func(ctx context.Context, bucket Bucket, subdirPrefix string) (bool, error) {
				return false, errors.New("filter error")
			},
			expectErr: true,
		},
		{
			name:       "no prefixes returned",
			prefixes:   []string{},
			filterFunc: func(ctx context.Context, bucket Bucket, subdirPrefix string) (bool, error) { return true, nil },
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var objectAttrs []*storage.ObjectAttrs
			for _, prefix := range tt.prefixes {
				objectAttrs = append(objectAttrs, &storage.ObjectAttrs{Prefix: prefix})
			}

			mockIterator := &mockObjectIterator{attrs: objectAttrs, err: tt.iteratorErr}
			mockBucket := &mockBucket{iteratorToReturn: mockIterator}

			dir, err := FindNewestDirInGcsBucket(ctx, "gs://any/path", mockBucket, "prefix", tt.filterFunc)

			if tt.expectErr {
				assert.Assert(t, err != nil)
			} else {
				assert.NilError(t, err)
				assert.Equal(t, tt.expectedDir, dir)
			}
		})
	}
}

func TestConverter(t *testing.T) {
	testCases := []struct {
		name         string
		inputDeps    []*api.TestCase_Dependency
		expectedDeps []*api.TestCase_Dependency
	}{
		{
			name:         "Empty input",
			inputDeps:    []*api.TestCase_Dependency{},
			expectedDeps: []*api.TestCase_Dependency{},
		},
		{
			name: "No conversion needed",
			inputDeps: []*api.TestCase_Dependency{
				{Value: "deployed:true"},
				{Value: "dep2:value"}, // Already in the correct format
			},
			expectedDeps: []*api.TestCase_Dependency{
				{Value: "deployed:true"},
				{Value: "dep2:value"},
			},
		},
		{
			name: "with servo_state",
			inputDeps: []*api.TestCase_Dependency{
				{Value: "servo_state:WORKING"},
			},
			expectedDeps: []*api.TestCase_Dependency{
				{Value: "label-servo_state:WORKING"},
			},
		},
		{
			name: "with servo_state and deployed",
			inputDeps: []*api.TestCase_Dependency{
				{Value: "servo_deployed:True"},
				{Value: "servo_state:WORKING"},
			},
			expectedDeps: []*api.TestCase_Dependency{
				{Value: "label-servo_deployed:True"},
				{Value: "label-servo_state:WORKING"},
			},
		},
		{
			name: "with servo_state and deployed",
			inputDeps: []*api.TestCase_Dependency{
				{Value: "servo_deployed:True"},
			},
			expectedDeps: []*api.TestCase_Dependency{
				{Value: "label-servo_deployed:True"},
			},
		},
		{
			name: "Legacy style conversion",
			inputDeps: []*api.TestCase_Dependency{
				{Value: "suite:foo_test"},
				{Value: "stable-version:12345.0.0"},
			},
			expectedDeps: []*api.TestCase_Dependency{
				{Value: "suite:foo_test"},
				{Value: "stable-version:12345.0.0"}, // The mock skylab functions in the current tests mean this does not get converted.
			},
		},
		{
			name: "Mixed dependencies",
			inputDeps: []*api.TestCase_Dependency{
				{Value: "suite:foo_test"},
				{Value: "some-other-dep"},
				{Value: "cros-version:12345.0.0"},
			},
			expectedDeps: []*api.TestCase_Dependency{
				{Value: "suite:foo_test"},
				{Value: "some-other-dep"},
				{Value: "cros-version:12345.0.0"}, // same again as above.
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actualDeps := Converter(tc.inputDeps)

			if len(tc.expectedDeps) != len(actualDeps) {
				// Check if slices have the same length
				t.Fatalf("%s: Expecting: %v, \n\tGot: %v, size does not match!", tc.name, tc.expectedDeps, actualDeps)
			}
			// Compare elements item by item
			for i := range tc.expectedDeps {
				assert.Equal(t, tc.expectedDeps[i].GetValue(), actualDeps[i].GetValue())
			}
		})
	}
}

func TestTfToCTPTestCase(t *testing.T) {
	testData := GenerateTestMetadata()[0]
	converted := tfToCTPTestCase(testData)
	if converted.GetName() != testData.GetTestCase().Id.GetValue() {
		t.Fatalf("misconversion of name. Got %s, expected %s", converted.GetName(), testData.GetTestCase().GetName())
	}
	if converted.Metadata != testData {
		t.Fatalf("Metadata does not match 1 to 1")
	}
}
