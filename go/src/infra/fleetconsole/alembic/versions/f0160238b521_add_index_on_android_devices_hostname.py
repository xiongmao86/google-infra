# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""add index on android devices hostname

Revision ID: f0160238b521
Revises: b95a7041bec8
Create Date: 2025-09-01 13:39:57.968732+00:00

"""
from typing import Sequence, Union

from alembic import op
import sqlalchemy as sa

# revision identifiers, used by Alembic.
revision: str = 'f0160238b521'
down_revision: Union[str, None] = 'b95a7041bec8'
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
  op.create_index("android_devices_hostname", "android_devices", ["hostname"])


def downgrade() -> None:
  op.drop_index("android_devices_hostname", "android_devices")
