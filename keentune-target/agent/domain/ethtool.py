# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
# pylint: disable=C,redefined-outer-name,unspecified-encoding,import-error,logging-format-interpolation,broad-except,no-self-use,protected-access,abstract-method,consider-using-with,too-many-instance-attributes,too-many-arguments,eval-used,fixme,attribute-defined-outside-init
import os
import logging

from agent.common.system import sysCommand
from agent.domain.base import BaseDomain

logger = logging.getLogger('common')


class Ethtool(BaseDomain):
    __domain__ = "ethtool"

    def _set_value(self, param_name:str, param_value):
        # 解析参数名，格式为：设备名.参数名
        if '.' not in param_name:
            raise Exception("Invalid parameter format. Use 'device.param' format")

        device, param = param_name.split('.', 1)

        # 支持的ethtool参数
        param_map = {
            'speed': lambda val: f"ethtool -s {device} speed {val}",
            'duplex': lambda val: f"ethtool -s {device} duplex {val}",
            'autoneg': lambda val: f"ethtool -s {device} autoneg {val}",
            'txqueuelen': lambda val: f"ethtool -G {device} tx {val}",
            'rxqueuelen': lambda val: f"ethtool -G {device} rx {val}",
            'rx-frames': lambda val: f"ethtool -C {device} rx-frames {val}",
            'tx-frames': lambda val: f"ethtool -C {device} tx-frames {val}",
            'rx-usecs': lambda val: f"ethtool -C {device} rx-usecs {val}",
            'tx-usecs': lambda val: f"ethtool -C {device} tx-usecs {val}"
        }

        if param not in param_map:
            raise Exception(f"Unsupported ethtool parameter: {param}")

        cmd = param_map[param](param_value)
        sysCommand(cmd, log=True)
        return param_value

    def _get_value(self, param_name:str):
        # 解析参数名，格式为：设备名.参数名
        if '.' not in param_name:
            raise Exception("Invalid parameter format. Use 'device.param' format")

        device, param = param_name.split('.', 1)

        # 支持的ethtool参数获取命令
        param_map = {
            'speed': f"ethtool {device} | grep 'Speed:' | awk '{{print $2}}' | sed 's/\//g'",
            'duplex': f"ethtool {device} | grep 'Duplex:' | awk '{{print $2}}'",
            'autoneg': f"ethtool {device} | grep 'Auto-negotiation:' | awk '{{print $2}}'",
            'txqueuelen': f"ethtool -g {device} | grep 'Tx:' | awk '{{print $2}}'",
            'rxqueuelen': f"ethtool -g {device} | grep 'Rx:' | awk '{{print $2}}'",
            'rx-frames': f"ethtool -c {device} | grep 'rx-frames:' | awk '{{print $2}}'",
            'tx-frames': f"ethtool -c {device} | grep 'tx-frames:' | awk '{{print $2}}'",
            'rx-usecs': f"ethtool -c {device} | grep 'rx-usecs:' | awk '{{print $2}}'",
            'tx-usecs': f"ethtool -c {device} | grep 'tx-usecs:' | awk '{{print $2}}'"
        }

        if param not in param_map:
            raise Exception(f"Unsupported ethtool parameter: {param}")

        return sysCommand(param_map[param], log=True)