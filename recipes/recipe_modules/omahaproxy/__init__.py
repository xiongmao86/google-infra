# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from . import api as _api
DEPS = [
  'recipe_engine/raw_io',
  'recipe_engine/url',
]


# TODO(phajdan.jr): provide coverage (http://crbug.com/693058).
DISABLE_STRICT_COVERAGE = True

API = _api.OmahaproxyApi
