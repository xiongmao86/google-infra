# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import luci_helper


if __name__ == "__main__":
    bbid = '8706642720404571985'
    test = 'tauto.bluetooth_AdapterSAHealth.sa_basic_test.floss'
    eqc1 = 'INTEL_HRP2_AX201__6.1____CONVERTIBLE'
    eqc2 = 'INTEL_HRP2_AX201__6.1____CHROMEBOX'
    hwids_chromebase = luci_helper.find_eqcs_for_tests_ddd(bbid=bbid, test=test, eqc_name=eqc1)
    hwids_chromebox = luci_helper.find_eqcs_for_tests_ddd(bbid=bbid, test=test, eqc_name=eqc2)
    hwid_intersect = list(set(hwids_chromebox) & set(hwids_chromebase))
    print(f'HWIDs that are part of both eqcs {eqc1} AND {eqc2} for test {test} and bbid {bbid}')
    [print(hwid) for hwid in sorted(hwid_intersect)]
