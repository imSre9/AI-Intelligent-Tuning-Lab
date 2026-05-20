# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import numpy as np

def normalization(x: np.array):
    """ Normalizing numpy matrix

    Args:
        x (np.array): matrix to normalize

    Returns:
        np.array
    """
    assert x.shape.__len__() == 1
    return (np.max(x) - x) / (np.max(x) - np.min(x))