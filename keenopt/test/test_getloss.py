# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import os
import sys
sys.path.insert(1, os.path.realpath('..'))
from copy import deepcopy
from keenopt.optimization import PmsOptim

def test_getloss():
    # generate data 
    knob = {'domain': 'sysctl', 'name': 'param.1', 'range': [0, 100], 'dtype': 'int', 'step': 1, 'base': '0'}
    knobs = []
    for i in range(10):
        knob_i = deepcopy(knob)
        knob_i['name'] = 'param.1'.replace("1",str(i))
        knobs.append(knob_i)
    baseline = {'score': {'negative': True, 'weight': 100, 'strict': False, 'base': [0.03]}}
    bench_score = {"score": [0.05,0.02,0.03]}

    # instantiate optimizer of pms
    optimizer = PmsOptim(
        opt_name = 'pms', 
        knobs = knobs, 
        baseline = baseline,
        max_iteration = 30,
        rule_list  = dict()
    )

    # call getLoss of optimizer
    loss = optimizer._getLoss(bench_score,0)

    # print result of loss
    print(loss)

if __name__ == '__main__':
    test_getloss()