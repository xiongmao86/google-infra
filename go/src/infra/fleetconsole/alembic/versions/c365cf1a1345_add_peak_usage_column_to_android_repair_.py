# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""add peak_usage column to android_repair_metrics

Revision ID: c365cf1a1345
Revises: f6a557d593a0
Create Date: 2025-08-27 13:09:30.823875+00:00

"""
from typing import Sequence, Union

from alembic import op
import sqlalchemy as sa

# revision identifiers, used by Alembic.
revision: str = 'c365cf1a1345'
down_revision: Union[str, None] = 'f6a557d593a0'
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
  op.add_column('android_repair_metrics',
                sa.Column('peak_usage', sa.Integer(), nullable=True))


def downgrade() -> None:
  op.drop_column('android_repair_metrics', 'peak_usage')
