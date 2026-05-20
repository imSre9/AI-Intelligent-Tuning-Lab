# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
# pylint: disable=C,redefined-outer-name,unspecified-encoding,import-error,logging-format-interpolation,broad-except,no-self-use,protected-access,abstract-method,consider-using-with,too-many-instance-attributes,too-many-arguments,eval-used,fixme,attribute-defined-outside-init
import os
import logging

from agent.common.system import sysCommand
from agent.domain.base import BaseDomain

logger = logging.getLogger('common')


class Disk(BaseDomain):
    __domain__ = "disk"
    __sysfs_path__ = "/sys/block"

    def _set_value(self, param_name:str, param_value):
        # 支持的磁盘参数
        supported_params = {
            'read_ahead_kb': lambda dev, val: os.path.join(self.__sysfs_path__, dev, 'queue', 'read_ahead_kb'),
            'nr_requests': lambda dev, val: os.path.join(self.__sysfs_path__, dev, 'queue', 'nr_requests'),
            'scheduler': lambda dev, val: os.path.join(self.__sysfs_path__, dev, 'queue', 'scheduler'),
            'add_random': lambda dev, val: os.path.join(self.__sysfs_path__, dev, 'queue', 'add_random'),
            'rotational': lambda dev, val: os.path.join(self.__sysfs_path__, dev, 'queue', 'rotational')
        }

        # 解析参数名，格式为：设备名.参数名
        if '.' not in param_name:
            raise Exception("Invalid parameter format. Use 'device.param' format")

        device, param = param_name.split('.', 1)
        if param not in supported_params:
            raise Exception(f"Unsupported disk parameter: {param}")

        param_path = supported_params[param](device, param_value)
        if not os.path.exists(param_path):
            raise Exception(f"Parameter path not found: {param_path}")

        sysCommand(f"echo {param_value} > {param_path}", log=True)
        return param_value

    def _get_value(self, param_name:str):
        # 支持的磁盘参数
        supported_params = {
            'read_ahead_kb': lambda dev: os.path.join(self.__sysfs_path__, dev, 'queue', 'read_ahead_kb'),
            'nr_requests': lambda dev: os.path.join(self.__sysfs_path__, dev, 'queue', 'nr_requests'),
            'scheduler': lambda dev: os.path.join(self.__sysfs_path__, dev, 'queue', 'scheduler'),
            'add_random': lambda dev: os.path.join(self.__sysfs_path__, dev, 'queue', 'add_random'),
            'rotational': lambda dev: os.path.join(self.__sysfs_path__, dev, 'queue', 'rotational')
        }

        # 解析参数名，格式为：设备名.参数名
        if '.' not in param_name:
            raise Exception("Invalid parameter format. Use 'device.param' format")

        device, param = param_name.split('.', 1)
        if param not in supported_params:
            raise Exception(f"Unsupported disk parameter: {param}")

        param_path = supported_params[param](device)
        if not os.path.exists(param_path):
            raise Exception(f"Parameter path not found: {param_path}")

        return sysCommand(f"cat {param_path}", log=True)