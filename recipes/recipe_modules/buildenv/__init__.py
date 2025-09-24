# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from . import api as _api
DEPS = [
    'recipe_engine/file',
    'recipe_engine/golang',
    'recipe_engine/nodejs',
    'recipe_engine/path',
]

API = _api.BuildEnvApi
