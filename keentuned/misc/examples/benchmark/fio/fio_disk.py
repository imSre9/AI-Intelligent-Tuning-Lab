# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
# -*- coding: utf-8 -*-
import re
import sys
import subprocess
import logging

"""
fio benchmark
"""

logger = logging.getLogger(__name__)

FIO_BIN = "/opt/benchmark-suite/bin/fio"

class Benchmark:
    def __init__(self):
        """Init benchmark
        """
        pass

    def prepare(self):
        # Check if fio is available
        result = subprocess.run(f"which {FIO_BIN}", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode != 0:
            # Try to use fio from PATH
            result = subprocess.run("which fio", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
            if result.returncode != 0:
                logger.error("fio not found")
                return False
        return True

    def run(self):
        """Run benchmark and parse output

        Return True and score list if running benchmark successfully, otherwise return False and empty list.
        """
        if not self.prepare():
            logger.error("prepare fio failed")
            return False, []

        # Run fio test
        fio_path = FIO_BIN
        result = subprocess.run("which fio", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode == 0:
            fio_path = "fio"
        
        cmd = f"{fio_path} --name=randrw --ioengine=libaio --rw=randrw --bs=4k --numjobs=4 --size=1G --runtime=30 --time_based --group_reporting"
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
            pattern_read_bw = re.compile(r'read:.*bw=([\d.]+)')
            pattern_write_bw = re.compile(r'write:.*bw=([\d.]+)')

            if not re.search(pattern_read_bw, self.out) or not re.search(pattern_write_bw, self.out):
                logger.error("can not parse output: {}".format(self.out))
                return False, []

            read_bw = float(re.search(pattern_read_bw, self.out).group(1))
            write_bw = float(re.search(pattern_write_bw, self.out).group(1))

            result = {
                "read_bw": read_bw,
                "write_bw": write_bw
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
