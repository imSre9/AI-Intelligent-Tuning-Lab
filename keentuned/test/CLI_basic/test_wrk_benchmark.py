# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import os
import sys
import logging
import time
import unittest

sys.path.append(os.path.abspath(os.path.join(os.getcwd(), "..")))

from common import deleteDependentData
from common import checkServerStatus
from common import sysCommand
from common import runParamTune

logger = logging.getLogger(__name__)


class TestWrkBenchmark(unittest.TestCase):
    def setUp(self) -> None:
        server_list = ["keentuned", "keentune-brain",
                       "keentune-target", "keentune-bench"]
        status = checkServerStatus(server_list)
        self.assertEqual(status, 0)
        self.restart_brain_server("pms", "tune")
        logger.info('start to run test_wrk_benchmark testcase')

    def tearDown(self) -> None:
        server_list = ["keentuned", "keentune-brain",
                       "keentune-target", "keentune-bench"]
        status = checkServerStatus(server_list)
        self.assertEqual(status, 0)
        deleteDependentData("param1")
        self.restart_brain_server("random", "tune")
        self.reset_keentuned("bench", "wrk_http_long.json")
        logger.info('the test_wrk_benchmark testcase finished')

    def check_param_tune_job(self, name):
        cmd = 'keentune param jobs'
        self.status, self.out, _ = sysCommand(cmd)
        self.assertEqual(self.status, 0)
        self.assertTrue(self.out.__contains__(name))

    def run_param_tune(self):
        self.status = runParamTune("param1")
        self.assertEqual(self.status, 0)
        self.check_param_tune_job("param1")

    def reset_keentuned(self, config, file):
        cmd = "sh conf/reset_keentuned.sh {} {}".format(config, file)
        self.status, self.out, _  = sysCommand(cmd)
        self.assertEqual(self.status, 0)
        self.assertIn("restart keentuned server successfully!", self.out)

    def restart_brain_server(self, algorithm, flag):
        cmd = "sh conf/restart_brain.sh {} {}".format(algorithm, flag)
        self.status, self.out, _  = sysCommand(cmd)
        self.assertEqual(self.status, 0)
        self.assertTrue(self.out.__contains__('restart brain server successfully!'))

    def test_http_long_FUN_base(self):
        self.reset_keentuned("bench", "wrk_http_long_base.json")
        self.run_param_tune()

    def test_http_long_FUN_head(self):
        self.reset_keentuned("bench", "wrk_http_long_head.json")
        self.run_param_tune()
    
    def test_http_long_FUN_high_concurrent(self):
        self.reset_keentuned("bench", "wrk_http_long_high_concurrent.json")
        self.run_param_tune()
    
    def test_http_long_FUN_large_scale(self):
        self.reset_keentuned("bench", "wrk_http_long_large_scale.json")
        self.run_param_tune()

    def test_http_long_FUN_long_time(self):
        self.reset_keentuned("bench", "wrk_http_long_long_time.json")
        self.run_param_tune()
    
    def test_http_long_FUN_stress(self):
        self.reset_keentuned("bench", "wrk_http_long_stress.json")
        self.run_param_tune()

    def test_http_short_FUN_base(self):
        self.reset_keentuned("bench", "wrk_http_short_base.json")
        self.run_param_tune()

    def test_http_short_FUN_head(self):
        self.reset_keentuned("bench", "wrk_http_short_head.json")
        self.run_param_tune()
    
    def test_http_short_FUN_high_concurrent(self):
        self.reset_keentuned("bench", "wrk_http_short_high_concurrent.json")
        self.run_param_tune()
    
    def test_http_short_FUN_large_scale(self):
        self.reset_keentuned("bench", "wrk_http_short_large_scale.json")
        self.run_param_tune()

    def test_http_short_FUN_long_time(self):
        self.reset_keentuned("bench", "wrk_http_short_long_time.json")
        self.run_param_tune()
    
    def test_http_short_FUN_stress(self):
        self.reset_keentuned("bench", "wrk_http_short_stress.json")
        self.run_param_tune()

    def test_https_long_FUN_base(self):
        self.reset_keentuned("bench", "wrk_https_long_base.json")
        self.run_param_tune()

    def test_https_long_FUN_head(self):
        self.reset_keentuned("bench", "wrk_https_long_head.json")
        self.run_param_tune()
    
    def test_https_long_FUN_high_concurrent(self):
        self.reset_keentuned("bench", "wrk_https_long_high_concurrent.json")
        self.run_param_tune()
    
    def test_https_long_FUN_large_scale(self):
        self.reset_keentuned("bench", "wrk_https_long_large_scale.json")
        self.run_param_tune()

    def test_https_long_FUN_long_time(self):
        self.reset_keentuned("bench", "wrk_https_long_long_time.json")
        self.run_param_tune()
    
    def test_https_long_FUN_stress(self):
        self.reset_keentuned("bench", "wrk_https_long_stress.json")
        self.run_param_tune()

    def test_https_short_FUN_base(self):
        self.reset_keentuned("bench", "wrk_https_short_base.json")
        self.run_param_tune()

    def test_https_short_FUN_head(self):
        self.reset_keentuned("bench", "wrk_https_short_head.json")
        self.run_param_tune()
    
    def test_https_short_FUN_high_concurrent(self):
        self.reset_keentuned("bench", "wrk_https_short_high_concurrent.json")
        self.run_param_tune()
    
    def test_https_short_FUN_large_scale(self):
        self.reset_keentuned("bench", "wrk_https_short_large_scale.json")
        self.run_param_tune()

    def test_https_short_FUN_long_time(self):
        self.reset_keentuned("bench", "wrk_https_short_long_time.json")
        self.run_param_tune()
    
    def test_https_short_FUN_stress(self):
        self.reset_keentuned("bench", "wrk_https_short_stress.json")
        self.run_param_tune()
