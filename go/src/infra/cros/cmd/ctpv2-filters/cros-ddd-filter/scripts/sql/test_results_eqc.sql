SELECT 
    test,
    eqc_name,
    hwid 
FROM `cros-test-analytics.resultdb.cros_test_results` 
WHERE parent_buildbucket_id = '{}' AND eqc_name is not NULL