# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
# -*- coding: utf-8 -*-
import re
import sys
import subprocess
import logging
import os

"""
mlc benchmark
"""

logger = logging.getLogger(__name__)

MLC_BIN = "/opt/benchmark-suite/bin/mlc"

class Benchmark:
    def __init__(self):
        """Init benchmark
        """
        pass

    def prepare(self):
        # Check if mlc is available
        result = subprocess.run(f"which {MLC_BIN}", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode != 0:
            # Try to use mlc from PATH
            result = subprocess.run("which mlc", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
            if result.returncode != 0:
                logger.error("mlc not found")
                return False
        return True

    def run(self):
        """Run benchmark and parse output

        Return True and score list if running benchmark successfully, otherwise return False and empty list.
        """
        if not self.prepare():
            logger.error("prepare mlc failed")
            return False, []

        # Run mlc latency test
        mlc_path = MLC_BIN
        result = subprocess.run("which mlc", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode == 0:
            mlc_path = "mlc"
        
        cmd = f"{mlc_path} --latency"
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
            
            # Parse latency results
            pattern_latency = re.compile(r'Average\s+Latency\s*=\s*([\d.]+)')

            if not re.search(pattern_latency, self.out):
                logger.error("can not parse latency output: {}".format(self.out))
                return False, []

            latency = float(re.search(pattern_latency, self.out).group(1))

            # Run mlc bandwidth test
            cmd = f"{mlc_path} --bandwidth"
            result = subprocess.run(
                cmd,
                shell=True,
                close_fds=True,
                stderr=subprocess.PIPE,
                stdout=subprocess.PIPE
            )
            self.out = result.stdout.decode('UTF-8', 'strict')
            self.error = result.stderr.decode('UTF-8', 'strict')
            if result.returncode != 0:
                logger.error(self.error)
                return False, []

            # Parse bandwidth results
            pattern_bandwidth = re.compile(r'AVG\s+:\s*([\d.]+)')

            if not re.search(pattern_bandwidth, self.out):
                logger.error("can not parse bandwidth output: {}".format(self.out))
                return False, []

            bandwidth = float(re.search(pattern_bandwidth, self.out).group(1))

            result = {
                "latency": latency,
                "bandwidth": bandwidth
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
