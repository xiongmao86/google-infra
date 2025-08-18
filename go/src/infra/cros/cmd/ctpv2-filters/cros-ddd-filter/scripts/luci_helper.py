# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import json
import subprocess
from typing import List, Dict

from google.cloud import bigquery



BQ_PROJECT = "cros-test-analytics"
BB_COMMAND = "bb get -steps -json"

class BBCLIError(Exception):
    """Custom exception for Build Bucket CLI failures."""
    def __init__(self, command, returncode, stdout, stderr):
        self.command = command
        self.returncode = returncode
        self.stdout = stdout
        self.stderr = stderr
        message = (
            f"Command '{' '.join(self.command)}' failed with return code {self.returncode}.\n"
            f"Stderr: {self.stderr.decode('utf-8', errors='replace')}"
        )
        super().__init__(message)


def _execute_command(command, file_path) -> Dict:
    os.makedirs('bbids', exist_ok=True)
    
    process = subprocess.Popen(
        command,
        shell=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )

    stdout, stderr = process.communicate()
    return_code = process.returncode

    if process.returncode != 0:
        raise BBCLIError(command, return_code, stdout, stderr)
    
    with open(file_path, 'r') as f:
        response = json.load(fp=f)
    return response
    

def get_test_results(sql_path: str, bbid: str) -> List[str]:
    client = bigquery.Client(project=BQ_PROJECT)
    with open(file=sql_path, mode="r", encoding="utf-8") as f:
        query = f.read()
    query = query.format(bbid)
    results = client.query(query=query)
    test_results_eqcs = {}

    for result in results:
        if not test_results_eqcs.get(result['test']):
            test_results_eqcs[result['test']] = {}
        if not test_results_eqcs[result['test']].get(result['eqc_name']):
            test_results_eqcs[result['test']][result['eqc_name']] = []
        test_results_eqcs[result['test']][result['eqc_name']].append(result['hwid'])
    return test_results_eqcs


def get_mo_results(bbid: str) -> List[str]:
    resp = get_middle_out_response(bbid=bbid)
    mo_results_eqcs = {}

    for req in resp['TrReqs']:
        hwid = req['NewReq']['scheduling_units'][0]['primary_target']['swarming_def']['dut_info']['DutType']['Chromeos']['hwid']
        for pbk in req['NewReq']['publish_keys']:
            eqc_name = pbk['key_values']['eqcName']
            tests = json.loads(pbk['key_values']['eqcTests'])
            for test in tests:
                if not mo_results_eqcs.get(test):
                    mo_results_eqcs[test] = {}
                if not mo_results_eqcs[test].get(eqc_name):
                    mo_results_eqcs[test][eqc_name] = []
                mo_results_eqcs[test][eqc_name].append(hwid)
    return mo_results_eqcs


def get_eqcs_hash_name_map(sql_path: str) -> List[str]:
    client = bigquery.Client(project=BQ_PROJECT)
    with open(file=sql_path, mode="r", encoding="utf-8") as f:
        query = f.read()
    results = client.query(query=query)
    hash_name_map = {
        dict(list(result.items()))['eqc_hash']: dict(list(result.items()))['eqc_name'] for result in results
    }
    return hash_name_map


def get_cros_ddd_filter_response(bbid: str) -> Dict:
    file_path = f'bbids/cros_ddd_filter-resp_{bbid}.json'
    command = f'{BB_COMMAND} {bbid} | jq -r \'.steps[]| select(.name | contains("cros-ddd-filter")) |.logs[]? | select(.name == "filter response") | .url\' | xargs ~/tmp/logdog cat > {file_path}'

    return _execute_command(command=command, file_path=file_path)


def get_middle_out_response(bbid: str) -> Dict:
    file_path = f'bbids/middle_out-resp_{bbid}.json'
    command = f'{BB_COMMAND} {bbid} | jq -r \'.steps[]| select(.name | contains("Middle Out")) |.logs[]? | select(.name == "Middle out output") | .url\' | xargs ~/tmp/logdog cat > {file_path}'

    return _execute_command(command=command, file_path=file_path)


def find_eqcs_for_tests_ddd(bbid:str, test:str, eqc_name:str) -> List[str]:
    resp = get_cros_ddd_filter_response(bbid=bbid)
    filter_test_case = [
        test_case 
        for test_case in resp['testCases'] 
        if test_case['name'] == test
    ]
    if filter_test_case:
        filter_eqc = [eqc for eqc in filter_test_case[0]['schedulingUnitOptions'] for pbk in eqc['publishKeys'] if pbk['keyValues']['eqcName'] == eqc_name]
    if filter_eqc:
        hwids = sorted([su['primaryTarget']['swarmingDef']['dutInfo']['chromeos']['hwid'] for su in filter_eqc[0]['schedulingUnits']])
    return hwids