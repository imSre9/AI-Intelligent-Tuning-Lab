# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import os
import sys
sys.path.insert(1, os.path.realpath('..'))
import unittest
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

    def test_keenopt_hord(self):
        max_iteration = 30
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
