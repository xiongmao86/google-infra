# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""add labels to android devices

Revision ID: 0ffa9cb3aeb1
Revises: f6a557d593a0
Create Date: 2025-08-28 13:29:30.167314+00:00

"""
from typing import Sequence, Union

from alembic import op
import sqlalchemy as sa
from sqlalchemy.dialects.postgresql import JSONB

# revision identifiers, used by Alembic.
revision: str = '0ffa9cb3aeb1'
down_revision: Union[str, None] = 'f6a557d593a0'
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
  op.add_column('android_devices', sa.Column('labels', JSONB, nullable=True))


def downgrade() -> None:
  op.drop_column('android_devices', 'labels')
