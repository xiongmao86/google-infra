// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dynamicvar

import (
	"context"
	"fmt"
)

type dynamicVarKey string

type dynamicVarValue struct {
	data any
}

func Set(ctx context.Context, key string, value any) context.Context {
	return context.WithValue(ctx, dynamicVarKey(key), dynamicVarValue{
		data: value,
	})
}

func Get[T any](ctx context.Context, key string) (T, error) {
	var zero T
	res := ctx.Value(dynamicVarKey(key))
	realRes, ok := res.(dynamicVarValue)
	if !ok {
		return zero, fmt.Errorf("key %q not associated with any value", key)
	}
	out, ok := realRes.data.(T)
	if !ok {
		return zero, fmt.Errorf("key %q associated with value of wrong type", key)
	}
	return out, nil
}
