# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from collections import Counter
import luci_helper



def find_unique_elements_with_duplicates(list1, list2):
    """
    Finds elements in list1 that are not present or appear more times in list2,
    considering duplicates.

    Args:
      list1: The first list.
      list2: The second list.

    Returns:
      A new list containing elements from list1 that are not in list2 or
      appear more times in list1 than in list2.
    """

    counter1 = Counter(list1)
    counter2 = Counter(list2)

    result = []
    for item, count1 in counter1.items():
        count2 = counter2.get(item, 0)
        if count1 > count2:
            result.extend([item] * (count1 - count2))
    return result

if __name__ == "__main__":
    ctp_bbid = '8707005076254819281'
    test_results = luci_helper.get_test_results(sql_path='sql/test_results_eqc.sql', bbid=ctp_bbid)
    mo_results = luci_helper.get_mo_results(bbid=ctp_bbid)
    eqc_diff_list = []
    for test in mo_results:
        for eqc_name in mo_results[test]:
            mo_list = mo_results[test][eqc_name]
            if not test_results.get(test) or not test_results[test].get(eqc_name):
                test_res_list = []
            else:
                test_res_list = test_results[test][eqc_name]
            diff = find_unique_elements_with_duplicates(mo_list, test_res_list)
            if diff:
                eqc_diff_list.append({'test': test, 'eqc_name': eqc_name, 'diff': diff})
                print(f"TEST: {test}\nEQC NAME: {eqc_name}\nDIFF: {diff}\n\n")
