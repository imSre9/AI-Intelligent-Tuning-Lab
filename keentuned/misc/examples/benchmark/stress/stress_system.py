# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
# -*- coding: utf-8 -*-
import re
import sys
import subprocess
import logging

"""
stress benchmark
"""

logger = logging.getLogger(__name__)

STRESS_BIN = "/opt/benchmark-suite/bin/stress"

class Benchmark:
    def __init__(self):
        """Init benchmark
        """
        pass

    def prepare(self):
        # Check if stress is available
        result = subprocess.run(f"which {STRESS_BIN}", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode != 0:
            # Try to use stress from PATH
            result = subprocess.run("which stress", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
            if result.returncode != 0:
                logger.error("stress not found")
                return False
        return True

    def run(self):
        """Run benchmark and parse output

        Return True and score list if running benchmark successfully, otherwise return False and empty list.
        """
        if not self.prepare():
            logger.error("prepare stress failed")
            return False, []

        # Run stress test
        stress_path = STRESS_BIN
        result = subprocess.run("which stress", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode == 0:
            stress_path = "stress"
        
        cmd = f"{stress_path} --cpu $(nproc) --io 4 --vm 2 --vm-bytes 512M --timeout 60s"
        result = subprocess.run(
            cmd,
            shell=True,
            close_fds=True,
            stderr=subprocess.PIPE,
            stdout=subprocess.PIPE
        )
        self.out = result.stdout.decode('UTF-8', 'strict')
        self.error = result.stderr.decode('UTF-8', 'strict')
        if result.returncode == 0:
            logger.info(self.out)
            
            # Stress test completed successfully
            success = 1

            result = {
                "success": success
            }

            result_str = ", ".join(["{} = {}".format(k, v) for k, v in result.items()])
            print(result_str)

            return True, result_str
        else:
            logger.error(self.error)
            return False, []


if __name__ == "__main__":
    bench = Benchmark()
    suc, res = bench.run()
