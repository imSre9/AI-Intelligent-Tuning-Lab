# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
# -*- coding: utf-8 -*-
import re
import sys
import subprocess
import logging
import time

"""
iperf3 benchmark
"""

logger = logging.getLogger(__name__)

IPERF3_BIN = "/opt/benchmark-suite/bin/iperf3"

class Benchmark:
    def __init__(self, target_ip):
        """Init benchmark

        Args:
            target_ip (string): target ip address
        """
        self.target_ip = target_ip

    def prepare(self):
        # Check if iperf3 is available
        result = subprocess.run(f"which {IPERF3_BIN}", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode != 0:
            # Try to use iperf3 from PATH
            result = subprocess.run("which iperf3", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
            if result.returncode != 0:
                logger.error("iperf3 not found")
                return False
        return True

    def run(self):
        """Run benchmark and parse output

        Return True and score list if running benchmark successfully, otherwise return False and empty list.
        """
        if not self.prepare():
            logger.error("prepare iperf3 failed")
            return False, []

        # Start iperf3 server on target machine in background
        logger.info("starting iperf3 server on target machine...")
        iperf3_path = IPERF3_BIN
        # Check if iperf3 is in PATH
        result = subprocess.run("which iperf3", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode == 0:
            iperf3_path = "iperf3"
        server_cmd = f"ssh {self.target_ip} '{iperf3_path} -s -D'"
        result = subprocess.run(server_cmd, shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
        if result.returncode != 0:
            logger.error("start iperf3 server failed")
            return False, []

        # Wait for server to start
        time.sleep(2)

        # Run iperf3 client test
        cmd = f"{iperf3_path} -c {self.target_ip} -t 10"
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
            pattern_bandwidth = re.compile(r'Sender.*Bytes.*\[(\d+\.\d+)\s+Gbits\/sec\]')

            if not re.search(pattern_bandwidth, self.out):
                logger.error("can not parse output: {}".format(self.out))
                return False, []

            bandwidth = float(re.search(pattern_bandwidth, self.out).group(1))

            result = {
                "bandwidth": bandwidth
            }

            result_str = ", ".join(["{} = {}".format(k, v) for k, v in result.items()])
            print(result_str)

            # Stop iperf3 server
            subprocess.run(f"ssh {self.target_ip} 'pkill iperf3'", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)

            return True, result_str
        else:
            logger.error(self.error)
            # Stop iperf3 server
            subprocess.run(f"ssh {self.target_ip} 'pkill iperf3'", shell=True, close_fds=True, stderr=subprocess.PIPE, stdout=subprocess.PIPE)
            return False, []


if __name__ == "__main__":
    if sys.argv.__len__() <= 1:
        print("'Target ip' is wanted: python3 iperf3_network.py [Target ip]")
        exit(1)
    bench = Benchmark(sys.argv[1])
    suc, res = bench.run()
