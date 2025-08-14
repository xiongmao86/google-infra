// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dynamicvar

import (
	"context"
	"fmt"
)

type dynamicVarKey string

type dynamicVarValue any

func Set(ctx context.Context, key string, value any) context.Context {
	return context.WithValue(ctx, dynamicVarKey(key), dynamicVarValue(value))
}

func Get(ctx context.Context, key string) (any, error) {
	res := ctx.Value(dynamicVarKey(key))
	realRes, ok := res.(dynamicVarValue)
	if ok {
		return realRes, nil
	}
	return nil, fmt.Errorf("key %q not associated with any value", key) 
}
