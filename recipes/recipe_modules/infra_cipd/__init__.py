# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


from . import api as _api
from . import test_api as _test_api
DEPS = [
    'recipe_engine/buildbucket',
    'recipe_engine/json',
    'recipe_engine/step',
]

API = _api.InfraCIPDApi
TEST_API = _test_api.InfraCIPDTestApi
