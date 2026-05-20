# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import os
import sys
sys.path.insert(1, os.path.realpath('..'))
from copy import deepcopy
import numpy as np
from keenopt.optimization import PmsOptim

def test_strategy():

    # generate data of optimizer
    knob = {'domain': 'sysctl', 'name': 'param.1', 'range': [0, 100], 'dtype': 'int', 'step': 1, 'base': '0'}
    knobs = []
    for i in range(10):
        knob_i = deepcopy(knob)
        knob_i['name'] = 'param.1'.replace("1",str(i))
        knobs.append(knob_i)
    baseline = {'score': {'negative': True, 'weight': 100, 'strict': False, 'base': [0.03]}}

    # generate data of strategy
    H_x = np.random.randint(0,100,size=[10,10])
    H_fx = np.random.random((10,1))

    # instantiate optimizer of pms
    optimizer = PmsOptim(
        opt_name = 'pms', 
        knobs = knobs, 
        baseline = baseline,
        max_iteration = 30,
        rule_list  = dict()
    )

    # call search function of strategy
    batch_points = optimizer.strategy.search(
                    x = H_x,
                    fx = H_fx,
                    iteration = 20,
                    surrogate = optimizer.surrogate)

    # print result of search
    print(batch_points)

if __name__ == '__main__':
    test_strategy()