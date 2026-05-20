# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import json
import requests
import unittest
import argparse

from copy import deepcopy
import numpy as np

from keenopt.common.simulation import *
from keenopt.fmin import fmin


class TestKeenopt(unittest.TestCase):
    def setUp(self) -> None:
        self.knob = {'domain': 'sysctl', 'name': 'param.1', 'range': [0, 100], 'dtype': 'int', 'step': 1, 'base': '0'}
        self.knobs = []

        for i in range(20):
            knob_i = deepcopy(self.knob)
            knob_i['name'] = 'param.1'.replace("1",str(i))
            self.knobs.append(knob_i)
        self.baseline = {'score': {'negative': True, 'weight': 100, 'strict': False, 'base': [0.03]}}
        self.problem = levy

    def tearDown(self) -> None:
        pass

    def test_keenopt_pms(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
        opt_name='pms',
        knobs=self.knobs,
        baseline=self.baseline,
        max_iteration=max_iteration,
        rule_list = dict(),
        sample_num=10,
        batch_size=5,
        normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_decisiontreeregressor_adaboostregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
             opt_name='ksh_decisiontreeregressor_adaboostregressor',
             knobs=self.knobs,
             baseline=self.baseline,
             max_iteration=max_iteration,
             rule_list=dict(),
             sample_num=10,
             batch_size=5,
             normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_decisiontreeregressor_bayesianridge(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_decisiontreeregressor_bayesianridge',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_decisiontreeregressor_elasticnet(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_decisiontreeregressor_elasticnet',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_decisiontreeregressor_gradientboostingregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_decisiontreeregressor_gradientboostingregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_decisiontreeregressor_nusvr(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_decisiontreeregressor_nusvr',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_decisiontreeregressor_randomforestregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_decisiontreeregressor_randomforestregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_larscv_adaboostregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_larscv_adaboostregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_larscv_bayesianridge(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_larscv_bayesianridge',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_larscv_elasticnet(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_larscv_elasticnet',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_larscv_gradientboostingregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_larscv_gradientboostingregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_larscv_nusvr(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_larscv_nusvr',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_larscv_randomforestregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_larscv_randomforestregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_lasso_adaboostregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_lasso_adaboostregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_lasso_bayesianridge(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_lasso_bayesianridge',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_lasso_elasticnet(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_lasso_elasticnet',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_lasso_gradientboostingregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_lasso_gradientboostingregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_lasso_nusvr(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_lasso_nusvr',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_lasso_randomforestregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_lasso_randomforestregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_linearregression_adaboostregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_linearregression_adaboostregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_linearregression_bayesianridge(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_linearregression_bayesianridge',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_linearregression_elasticnet(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_linearregression_elasticnet',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_linearregression_gradientboostingregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_linearregression_gradientboostingregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_linearregression_nusvr(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_linearregression_nusvr',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_linearregression_randomforestregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_linearregression_randomforestregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_ridge_adaboostregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_ridge_adaboostregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_ridge_bayesianridge(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_ridge_bayesianridge',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_ridge_elasticnet(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_ridge_elasticnet',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_ridge_gradientboostingregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_ridge_gradientboostingregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_ridge_nusvr(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_ridge_nusvr',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_ksh_ridge_randomforestregressor(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='ksh_ridge_randomforestregressor',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_hord(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='hord',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_hord(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='hord',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_bgcs(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='bgcs',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)

    def test_keenopt_lamcts(self):
        max_iteration = 100
        trails = fmin(fn=self.problem,
                opt_name='lamcts',
                knobs=self.knobs,
                baseline=self.baseline,
                max_iteration=max_iteration,
                rule_list=dict(),
                sample_num=10,
                batch_size=5,
                normalize=False)
        param_lens = [len(trail[0]) for trail in trails]
        scores = np.array([list(trail[1].values()) for trail in trails])
        self.assertEqual(len(trails),max_iteration)
        self.assertEqual(np.unique(param_lens).shape[0],1)
        self.assertEqual(np.unique(param_lens)[0],len(self.knobs))
        self.assertEqual(scores[~np.isnan(scores)].shape[0],max_iteration)
