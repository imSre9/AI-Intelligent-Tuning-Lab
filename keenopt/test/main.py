# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import os
import sys
import unittest
from test_keenopt import TestKeenopt
from test_keenopt_performance import TestKeenoptPerformance

def RunModelCase():
    suite = unittest.TestSuite()
    suite.addTest(TestKeenopt('test_keenopt_pms'))
    suite.addTest(TestKeenopt('test_keenopt_hord'))
    suite.addTest(TestKeenopt('test_keenopt_bgcs'))
    suite.addTest(TestKeenopt('test_keenopt_lamcts'))   
    suite.addTest(TestKeenopt('test_keenopt_ksh_decisiontreeregressor_adaboostregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_decisiontreeregressor_adaboostregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_decisiontreeregressor_bayesianridge'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_decisiontreeregressor_elasticnet'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_decisiontreeregressor_gradientboostingregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_decisiontreeregressor_nusvr'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_decisiontreeregressor_randomforestregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_larscv_adaboostregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_larscv_bayesianridge'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_larscv_elasticnet'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_larscv_gradientboostingregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_larscv_nusvr'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_larscv_randomforestregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_lasso_adaboostregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_lasso_bayesianridge'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_lasso_elasticnet'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_lasso_gradientboostingregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_lasso_nusvr'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_lasso_randomforestregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_linearregression_adaboostregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_linearregression_bayesianridge'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_linearregression_elasticnet'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_linearregression_gradientboostingregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_linearregression_nusvr'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_linearregression_randomforestregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_ridge_adaboostregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_ridge_bayesianridge'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_ridge_elasticnet'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_ridge_gradientboostingregressor'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_ridge_nusvr'))
    suite.addTest(TestKeenopt('test_keenopt_ksh_ridge_randomforestregressor'))
    suite.addTest(TestKeenoptPerformance('test_pms_tpe_ackley_performance'))
    suite.addTest(TestKeenoptPerformance('test_pms_tpe_levy_performance'))
    suite.addTest(TestKeenoptPerformance('test_pms_tpe_rastrigin_performance'))
    suite.addTest(TestKeenoptPerformance('test_pms_tpe_rosenbrock_performance'))
    suite.addTest(TestKeenoptPerformance('test_pms_tpe_ackley_efficiency'))
    suite.addTest(TestKeenoptPerformance('test_pms_tpe_levy_efficiency'))
    suite.addTest(TestKeenoptPerformance('test_pms_tpe_rastrigin_efficiency'))
    suite.addTest(TestKeenoptPerformance('test_pms_tpe_rosenbrock_efficiency'))
    return suite

if __name__ == '__main__':
    print("--------------- start to run test cases ---------------")
    runner = unittest.TextTestRunner(verbosity=2)
    runner.run(RunModelCase())
    print("--------------- run test cases end ---------------")
