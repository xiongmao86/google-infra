# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


from . import api as _api
from . import test_api as _test_api
DEPS = [
    'depot_tools/depot_tools',
    'depot_tools/gerrit',
    'depot_tools/git',
    'depot_tools/git_cl',
    'recipe_engine/buildbucket',
    'recipe_engine/context',
    'recipe_engine/file',
    'recipe_engine/futures',
    'recipe_engine/json',
    'recipe_engine/led',
    'recipe_engine/path',
    'recipe_engine/proto',
    'recipe_engine/random',
    'recipe_engine/raw_io',
    'recipe_engine/step',
    'recipe_engine/time',
]

API = _api.RecipeAutorollerApi
TEST_API = _test_api.RecipeAutorollerTestApi
