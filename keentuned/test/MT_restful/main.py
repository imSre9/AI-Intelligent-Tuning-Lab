# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import os
import sys
import unittest

sys.path.append(os.path.abspath(os.path.join(os.getcwd(), "..")))

from MT_restful.test_keentuned_cmd import TestKeentunedCmd
from MT_restful.test_keentuned_write import TestKeentunedWrite
from MT_restful.test_keentuned_read import TestKeentunedRead
from MT_restful.test_keentuned_benchmark_result import TestKeentunedBenchmarkResult
from MT_restful.test_keentuned_sensitize_result import TestKeentunedSensitizeResult


def RunModelCase():
    suite = unittest.TestSuite()
    suite.addTest(TestKeentunedCmd('test_keentuned_server_FUN_cmd'))
    suite.addTest(TestKeentunedWrite('test_keentuned_server_FUN_write'))
    suite.addTest(TestKeentunedRead('test_keentuned_server_FUN_read'))
    suite.addTest(TestKeentunedBenchmarkResult('test_keentuned_server_FUN_benchmark_result'))
    suite.addTest(TestKeentunedSensitizeResult('test_keentuned_server_FUN_sensitize_result'))
    return suite


if __name__ == '__main__':
    runner = unittest.TextTestRunner(verbosity=2)
    runner.run(RunModelCase())
