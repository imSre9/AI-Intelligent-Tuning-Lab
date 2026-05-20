# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import os
import sys
sys.path.insert(1, os.path.realpath('..'))
from copy import deepcopy
from keenopt.common.simulation import *
from keenopt.fmin import fmin


def test_fmin():
    # generate data of fmin
    knob = {'domain': 'sysctl', 'name': 'param.1', 'range': [0, 100], 'dtype': 'int', 'step': 1, 'base': '0'}
    knobs = []
    for i in range(3):
        knob_i = deepcopy(knob)
        knob_i['name'] = 'param.1'.replace("1",str(i))
        knobs.append(knob_i)
    baseline = {'score': {'negative': True, 'weight': 100, 'strict': False, 'base': [0.03]}}
    problem = levy
    max_iteration = 20

    # call fmin
    trails = fmin(fn=problem,
    opt_name='pms',
    knobs=knobs,
    baseline=baseline,
    max_iteration=max_iteration,
    rule_list = dict(),
    sample_num=10,
    batch_size=5,
    normalize=False)

    # print result of fmin
    print(trails)

if __name__ == '__main__':
    test_fmin()


