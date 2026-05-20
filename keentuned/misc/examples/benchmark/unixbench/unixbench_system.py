# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
# -*- coding: utf-8 -*-
import re
import sys
import subprocess
import logging
import os

"""
unixbench benchmark
"""

logger = logging.getLogger(__name__)

UNIXBENCH_DIR = "/opt/benchmark-suite/bin/unixbench"

class Benchmark:
    def __init__(self):
        """Init benchmark
        """
        pass

    def prepare(self):
        # Check if unixbench is available
        if not os.path.exists(UNIXBENCH_DIR):
            # Try to find unixbench in PATH
            result = subprocess.run("which Run", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
            if result.returncode != 0:
                logger.error("unixbench not found")
                return False
        return True

    def run(self):
        """Run benchmark and parse output

        Return True and score list if running benchmark successfully, otherwise return False and empty list.
        """
        if not self.prepare():
            logger.error("prepare unixbench failed")
            return False, []

        # Run unixbench test
        unixbench_path = UNIXBENCH_DIR
        if not os.path.exists(unixbench_path):
            # Try to use Run from PATH
            result = subprocess.run("which Run", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
            if result.returncode == 0:
                unixbench_path = os.path.dirname(result.stdout.decode('UTF-8').strip())
            else:
                logger.error("unixbench Run script not found")
                return False, []
        
        cmd = f"cd {unixbench_path} && ./Run -c $(nproc)"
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
            
            # Parse results
            pattern_score = re.compile(r'\s+System Benchmarks Index Score\s*=\s*([\d.]+)')

            if not re.search(pattern_score, self.out):
                logger.error("can not parse output: {}".format(self.out))
                return False, []

            score = float(re.search(pattern_score, self.out).group(1))

            result = {
                "score": score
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
