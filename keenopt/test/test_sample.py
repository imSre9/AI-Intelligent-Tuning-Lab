# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import os
import sys
sys.path.insert(1, os.path.realpath('..'))
from copy import deepcopy
from keenopt.searchspace.searchspace import SearchSpace
from keenopt.sample_func.sample_func import random 

def test_sample():

    # generate data
    knob = {'domain': 'sysctl', 'name': 'param.1', 'range': [0, 100], 'dtype': 'int', 'step': 1, 'base': '0'}
    knobs = []
    for i in range(5):
        knob_i = deepcopy(knob)
        knob_i['name'] = 'param.1'.replace("1",str(i))
        knobs.append(knob_i)

    parameters = {}
    for knob in knobs:
        parameters[knob['name']] = knob
    
    # instantiate optimizer of pms
    searchspace = SearchSpace(parameters)

    # call random sample function
    pts_queue = random(
                pts_num = 5,
                searchspace = searchspace
            )

    # print result of search
    print(pts_queue)

if __name__ == '__main__':
    test_sample()