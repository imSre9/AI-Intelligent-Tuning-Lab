# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
# -*- coding: utf-8 -*-
import re
import sys
import subprocess
import logging

"""
stream benchmark
"""

logger = logging.getLogger(__name__)

STREAM_BIN = "/opt/benchmark-suite/bin/stream"

class Benchmark:
    def __init__(self):
        """Init benchmark
        """
        pass

    def prepare(self):
        # Check if stream is available
        result = subprocess.run(f"which {STREAM_BIN}", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode != 0:
            # Try to use stream from PATH
            result = subprocess.run("which stream", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
            if result.returncode != 0:
                logger.error("stream not found")
                return False
        return True

    def run(self):
        """Run benchmark and parse output

        Return True and score list if running benchmark successfully, otherwise return False and empty list.
        """
        if not self.prepare():
            logger.error("prepare stream failed")
            return False, []

        # Use stream from benchmark suite
        stream_path = STREAM_BIN
        result = subprocess.run("which stream", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode == 0:
            stream_path = "stream"
        
        cmd = f"OMP_NUM_THREADS=$(nproc) {stream_path}"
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
            pattern_copy = re.compile(r'Copy:\s+([\d.]+)')
            pattern_scale = re.compile(r'Scale:\s+([\d.]+)')
            pattern_add = re.compile(r'Add:\s+([\d.]+)')
            pattern_triad = re.compile(r'Triad:\s+([\d.]+)')

            if not re.search(pattern_copy, self.out) or not re.search(pattern_scale, self.out) or not re.search(pattern_add, self.out) or not re.search(pattern_triad, self.out):
                logger.error("can not parse output: {}".format(self.out))
                return False, []

            copy = float(re.search(pattern_copy, self.out).group(1))
            scale = float(re.search(pattern_scale, self.out).group(1))
            add = float(re.search(pattern_add, self.out).group(1))
            triad = float(re.search(pattern_triad, self.out).group(1))

            result = {
                "Copy": copy,
                "Scale": scale,
                "Add": add,
                "Triad": triad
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
