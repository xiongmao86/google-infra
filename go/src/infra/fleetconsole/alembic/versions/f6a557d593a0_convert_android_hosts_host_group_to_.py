# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""convert android_hosts host_group to array

Revision ID: f6a557d593a0
Revises: c2deaee487c9
Create Date: 2025-08-11 09:29:53.060037+00:00

"""
from typing import Sequence, Union

from alembic import op
import sqlalchemy as sa

# revision identifiers, used by Alembic.
revision: str = 'f6a557d593a0'
down_revision: Union[str, None] = 'c2deaee487c9'
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
  op.add_column('android_hosts', sa.Column('temp_host_group',
                                           sa.ARRAY(sa.Text)))
  op.execute("UPDATE android_hosts SET temp_host_group = ARRAY[host_group]")
  op.drop_column('android_hosts', 'host_group')
  op.alter_column(
      'android_hosts', 'temp_host_group', new_column_name='host_group')


def downgrade() -> None:
  op.add_column('android_hosts', sa.Column('temp_host_group', sa.Text))
  # postgres arrays have one based indexing, there for [1] is the first element
  op.execute("UPDATE android_hosts SET temp_host_group = host_group[1]")
  op.drop_column('android_hosts', 'host_group')
  op.alter_column(
      'android_hosts', 'temp_host_group', new_column_name='host_group')
