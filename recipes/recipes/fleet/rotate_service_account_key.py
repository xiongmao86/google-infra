# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Recipe to check and rotate a Google Cloud service account key.

This recipe automates the process of rotating a service account key if it's
expiring within a defined threshold. The key is fetched from and uploaded to
Google Cloud Secret Manager. It handles key creation, deletion of old keys
to stay under the limit, and secret creation if needed.

If the current key is valid for longer than the specified threshold, this
recipe is a no-op.
"""

import datetime
import json

from recipe_engine import post_process
from recipe_engine import recipe_api
from recipe_engine.recipe_api import Property

DEPS = [
    'recipe_engine/cipd',
    'recipe_engine/context',
    'recipe_engine/file',
    'recipe_engine/json',
    'recipe_engine/path',
    'recipe_engine/properties',
    'recipe_engine/raw_io',
    'recipe_engine/step',
    'recipe_engine/time',
]

PROPERTIES = {
    'service_account_email':
        Property(kind=str, help='Service account email to rotate'),
    'secret_manager_project':
        Property(kind=str, help='GCP project ID for Secret Manager'),
    'secret_name':
        Property(kind=str, help='Secret name in Secret Manager'),
    'threshold_days':
        Property(
            kind=int,
            default=10,
            help='Rotate key if expiration is within this many days'),
    'max_keys':
        Property(
            kind=int,
            default=7,
            help='Maximum number of keys to keep before deleting the oldest. '
            'GCloud limit is 10.'),
}


def RunSteps(api, service_account_email, secret_manager_project, secret_name,
             threshold_days, max_keys):
  """Checks and rotates the service account key if needed."""

  def ensure_gcloud():
    """Ensures gcloud is installed and returns the path to its bin directory."""
    gcloud_path = api.path.cache_dir.joinpath('builder', 'gcloudsdk')
    ensure_file = api.cipd.EnsureFile()
    ensure_file.add_package('infra/3pp/tools/gcloud/${platform}',
                            'version:2@463.0.0.chromium.4')
    api.cipd.ensure(gcloud_path, ensure_file)
    return gcloud_path

  def fetch_secret():
    """Fetches the latest secret version."""
    step_result = api.step(
        name='fetch secret',
        cmd=[
            'gcloud', 'secrets', 'versions', 'access', 'latest', '--secret',
            secret_name, '--project', secret_manager_project
        ],
        stdout=api.raw_io.output_text(add_output_log=True),
        stderr=api.raw_io.output_text(add_output_log=True),
        ok_ret='any')
    if step_result.retcode == 0:
      return step_result.stdout
    if 'NOT_FOUND' in step_result.stderr:
      step_result.presentation.step_text = 'Secret not found, will create.'
      return None
    # Raise an infra failure for any other error
    raise api.step.InfraFailure(f"Failed to fetch secret: {step_result.stderr}")

  def extract_key_id(key_data):
    """Extracts service account key ID from key data."""
    try:
      return api.json.loads(key_data)['private_key_id']
    except Exception as e:
      raise api.step.StepFailure(f'Error extracting key ID: {e}')

  def extract_client_email(key_data):
    """Extracts service account client email from key data."""
    try:
      return api.json.loads(key_data)['client_email']
    except Exception as e:
      raise api.step.StepFailure(f'Error extracting client email: {e}')

  def get_key_expiration(key_id, step_name='get key expiration'):
    """Gets key expiration date."""
    step_result = api.step(
        name=step_name,
        cmd=[
            'gcloud', 'iam', 'service-accounts', 'keys', 'list',
            '--iam-account', service_account_email, '--project',
            secret_manager_project, '--filter', f'name~{key_id}',
            '--format=value(validBeforeTime)'
        ],
        stdout=api.raw_io.output_text())
    expiration_time = step_result.stdout.strip()
    if not expiration_time:
      raise api.step.StepFailure('Could not retrieve key expiration time.')
    return expiration_time

  def key_expiring(expiration_time_str):
    """Checks if the key is expiring within the threshold."""
    expiration_time = datetime.datetime.strptime(expiration_time_str,
                                                 '%Y-%m-%dT%H:%M:%SZ')
    current_time = api.time.utcnow()
    remaining_delta = expiration_time - current_time
    remaining_days = remaining_delta.days

    step_result = api.step.active_result
    if remaining_days > threshold_days:
      step_result.presentation.logs['summary'] = (
          f'Key is valid, expires in {remaining_days} days '
          f'(threshold: {threshold_days} days).')
      return False
    else:
      step_result.presentation.logs['summary'] = (
          f'Key expires in {remaining_days} days '
          f'(threshold: {threshold_days} days). Rotation needed.')
      return True

  def check_rotation_needed():
    """Checks if the service account key needs to be rotated."""
    with api.step.nest('check rotation needed'):
      key_data = fetch_secret()
      if key_data is None:
        return True  # Secret doesn't exist

      key_id = extract_key_id(key_data)
      client_email = extract_client_email(key_data)
      if client_email != service_account_email:
        raise api.step.StepFailure(
            f'Mismatched service account email in secret: {client_email}')

      expiration_time_str = get_key_expiration(
          key_id, step_name='get key expiration')
      return key_expiring(expiration_time_str)

  def count_keys():
    """Counts the number of keys for the service account."""
    step_result = api.step(
        name='count keys',
        cmd=[
            'gcloud', 'iam', 'service-accounts', 'keys', 'list',
            '--iam-account', service_account_email, '--project',
            secret_manager_project, '--format=value(keyId)'
        ],
        stdout=api.raw_io.output_text())
    return len(step_result.stdout.strip().split(
        '\n')) if step_result.stdout.strip() else 0

  def delete_oldest_key():
    """Deletes the oldest key for the service account."""
    with api.step.nest('delete oldest key'):
      oldest_key_result = api.step(
          name='list oldest key',
          cmd=[
              'gcloud', 'iam', 'service-accounts', 'keys', 'list',
              '--iam-account', service_account_email, '--project',
              secret_manager_project, '--format=value(KEY_ID)',
              '--sort-by=validAfterTime', '--limit=1'
          ],
          stdout=api.raw_io.output_text())
      oldest_key = oldest_key_result.stdout.strip()

      if oldest_key:
        api.step(
            name='delete key',
            cmd=[
                'gcloud', 'iam', 'service-accounts', 'keys', 'delete',
                oldest_key, '--iam-account', service_account_email, '--project',
                secret_manager_project, '-q'
            ])
        api.step.active_result.presentation.step_text = (f'Deleted oldest key: '
                                                         '{oldest_key}')
      else:
        api.step(
            name='no key to delete',
            cmd=None).presentation.step_text = 'No key found to delete.'

  def create_and_upload_key():
    """Creates a new key and uploads it to Secret Manager."""
    with api.step.nest('create and upload key'):
      temp_key_file = api.path.mkstemp()
      try:
        api.step(
            name='create key',
            cmd=[
                'gcloud', 'iam', 'service-accounts', 'keys', 'create',
                temp_key_file, '--iam-account', service_account_email,
                '--project', secret_manager_project, '-q'
            ])

        describe_result = api.step(
            name='describe secret',
            cmd=[
                'gcloud', 'secrets', 'describe', secret_name, '--project',
                secret_manager_project
            ],
            ok_ret='any')
        if describe_result.retcode != 0:
          api.step(
              name='create secret',
              cmd=[
                  'gcloud', 'secrets', 'create', secret_name, '--project',
                  secret_manager_project, '--replication-policy=automatic'
              ])

        api.step(
            name='add secret version',
            cmd=[
                'gcloud', 'secrets', 'versions', 'add', secret_name,
                '--project', secret_manager_project, '--data-file',
                temp_key_file, '-q'
            ])

        key_data = api.file.read_json(
            'read key data',
            temp_key_file,
        )
        if not key_data:
          return None
        new_key_id = key_data['private_key_id']
        api.step.active_result.presentation.logs['new_key_id'] = new_key_id
        return new_key_id
      finally:
        api.file.remove('remove temp key', temp_key_file)

  gcloud_path = ensure_gcloud()
  with api.context(env_prefixes={'PATH': [gcloud_path.joinpath('bin')]}):
    if not check_rotation_needed():
      api.step(
          'result', cmd=None).presentation.step_text = (
              'Key in Secret Manager is still valid. No rotation needed.')
      return

    key_count = count_keys()
    api.step(
        'key count result',
        cmd=None).presentation.step_text = f'Current key count: {key_count}'

    if key_count >= max_keys:
      delete_oldest_key()

    new_key_id = create_and_upload_key()

    if new_key_id:
      new_expiration = get_key_expiration(
          new_key_id, step_name='get new key expiration')
      summary = (f'Service account key rotated.\n'
                 f'New Key ID: {new_key_id}\n'
                 f'New Expiration: {new_expiration}')
      api.step('rotation complete', cmd=None).presentation.step_text = summary
    else:
      raise api.step.StepFailure('Failed to create and upload new key.')


def GenTests(api):
  DEFAULT_PROPS = api.properties(
      service_account_email='test@example.com',
      secret_manager_project='test-project',
      secret_name='test-secret',
      threshold_days=30,
      max_keys=7)

  TIME_SEED = api.time.seed(
      datetime.datetime(2025, 9, 25, 10, 0, 0).timestamp())
  TIME_STEP = api.time.step(0)

  def secret_data(key_id='test_key_id', client_email='test@example.com'):
    return {"private_key_id": key_id, "client_email": client_email}

  def gcloud_ts(timestamp):
    return api.raw_io.output_text(timestamp)

  yield api.test(
      'basic_rotation_needed',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text(json.dumps(secret_data()))),
      api.step_data(
          'check rotation needed.get key expiration',
          stdout=gcloud_ts('2025-10-15T12:00:00Z')),
      api.step_data('count keys', stdout=api.raw_io.output_text('key1')),
      api.step_data('create and upload key.describe secret', retcode=0),
      api.step_data('create and upload key.read key data',
                    api.file.read_json(secret_data(key_id='new_key'))),
      api.step_data(
          'get new key expiration', stdout=gcloud_ts('2026-01-15T12:00:00Z')),
      api.post_process(post_process.MustRun,
                       'create and upload key.add secret version'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'no_rotation_needed',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text(json.dumps(secret_data()))),
      api.step_data(
          'check rotation needed.get key expiration',
          stdout=gcloud_ts('2025-12-31T12:00:00Z')),
      api.post_process(post_process.DoesNotRun, 'count keys'),
      api.post_process(
          post_process.StepTextEquals, 'result',
          'Key in Secret Manager is still valid. No rotation needed.'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'secret_not_found_create',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stderr=api.raw_io.output_text('NOT_FOUND: Secret not found'),
          retcode=1),
      api.step_data('count keys', stdout=api.raw_io.output_text('')),
      api.step_data('create and upload key.describe secret', retcode=1),
      api.step_data('create and upload key.read key data',
                    api.file.read_json(secret_data(key_id='new_key'))),
      api.step_data(
          'get new key expiration', stdout=gcloud_ts('2026-01-15T12:00:00Z')),
      api.post_process(post_process.MustRun,
                       'create and upload key.create secret'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'too_many_keys_delete_oldest',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text(json.dumps(secret_data()))),
      api.step_data(
          'check rotation needed.get key expiration',
          stdout=gcloud_ts('2025-10-15T12:00:00Z')),
      api.step_data(
          'count keys',
          stdout=api.raw_io.output_text('\n'.join(
              [f'key{i}' for i in range(10)]))),
      api.step_data(
          'delete oldest key.list oldest key',
          stdout=api.raw_io.output_text('oldest_key_id')),
      api.step_data('create and upload key.describe secret', retcode=0),
      api.step_data('create and upload key.read key data',
                    api.file.read_json(secret_data(key_id='new_key'))),
      api.step_data(
          'get new key expiration', stdout=gcloud_ts('2026-01-15T12:00:00Z')),
      api.post_process(post_process.MustRun, 'delete oldest key.delete key'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'email_mismatch',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text(
              json.dumps(secret_data(client_email='wrong@example.com')))),
      api.expect_status('FAILURE'),
      api.post_process(post_process.StepFailure, 'check rotation needed'),
      api.post_process(
          post_process.SummaryMarkdown,
          'Mismatched service account email in secret: wrong@example.com'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'get_expiration_fail',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text(json.dumps(secret_data()))),
      api.step_data(
          'check rotation needed.get key expiration',
          stdout=api.raw_io.output_text('')  # No expiration time
      ),
      api.expect_status('FAILURE'),
      api.post_process(post_process.StepFailure, 'check rotation needed'),
      api.post_process(post_process.SummaryMarkdown,
                       'Could not retrieve key expiration time.'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'delete_oldest_no_key',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text(json.dumps(secret_data()))),
      api.step_data(
          'check rotation needed.get key expiration',
          stdout=gcloud_ts('2025-10-15T12:00:00Z')  # Expires soon
      ),
      api.step_data(
          'count keys',
          stdout=api.raw_io.output_text('\n'.join(
              [f'key{i}' for i in range(10)]))),
      api.step_data(
          'delete oldest key.list oldest key',
          stdout=api.raw_io.output_text('')),
      api.step_data('create and upload key.describe secret', retcode=0),
      api.step_data('create and upload key.read key data',
                    api.file.read_json(secret_data(key_id='new_key'))),
      api.step_data(
          'get new key expiration', stdout=gcloud_ts('2026-01-15T12:00:00Z')),
      api.post_process(post_process.MustRun,
                       'delete oldest key.no key to delete'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'create_key_fail',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text(json.dumps(secret_data()))),
      api.step_data(
          'check rotation needed.get key expiration',
          stdout=gcloud_ts('2025-10-15T12:00:00Z')  # Expires soon
      ),
      api.step_data('count keys', stdout=api.raw_io.output_text('key1')),
      api.step_data('create and upload key.describe secret', retcode=0),
      api.step_data('create and upload key.read key data',
                    api.file.read_json(None)),
      api.expect_status('FAILURE'),
      api.post_process(post_process.SummaryMarkdown,
                       'Failed to create and upload new key.'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'invalid_json',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text('not json')),
      api.expect_status('FAILURE'),
      api.post_process(post_process.StepFailure, 'check rotation needed'),
      api.post_process(post_process.SummaryMarkdownRE,
                       'Error extracting key ID'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'missing_key_id',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text(
              json.dumps({"client_email": "test@example.com"}))),
      api.expect_status('FAILURE'),
      api.post_process(post_process.StepFailure, 'check rotation needed'),
      api.post_process(post_process.SummaryMarkdownRE,
                       'Error extracting key ID'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'missing_client_email',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stdout=api.raw_io.output_text(
              json.dumps({"private_key_id": "test_key_id"}))),
      api.expect_status('FAILURE'),
      api.post_process(post_process.StepFailure, 'check rotation needed'),
      api.post_process(post_process.SummaryMarkdownRE,
                       'Error extracting client email'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'fetch_secret_fails',
      DEFAULT_PROPS,
      TIME_SEED,
      TIME_STEP,
      api.step_data(
          'check rotation needed.fetch secret',
          stderr=api.raw_io.output_text('Permission denied or other error'),
          retcode=1),
      api.expect_status('INFRA_FAILURE'),
      api.post_process(
          post_process.SummaryMarkdownRE,
          'Failed to fetch secret: Permission denied or other error'),
      api.post_process(post_process.DropExpectation),
  )
