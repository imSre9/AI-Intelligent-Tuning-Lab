# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import os
import sys
sys.path.insert(1, os.path.realpath('..'))
import numpy as np
from keenopt.surrogate.MLP_regression import MLPRegressSurrogate

def test_surrogate():
    # generate data
    H_x = np.random.randint(0,100,size=[10,10])
    H_fx = np.random.random((10,1))
    pred_x = np.random.randint(0,100,size=[1,10])

    # instantiate surrogate of mlp
    surrogate = MLPRegressSurrogate(
            x_dim = 10,
            fx_dim = 1,
        )

    # fit surrogate
    surrogate._fit(x_train= H_x,
             fx_train = H_fx)

    # predict fx
    pred_fx = surrogate.eval(pred_x)

     # print result of prediction
    print(pred_fx)


if __name__ == '__main__':
    test_surrogate()