# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
# pylint: disable=C,redefined-outer-name,unspecified-encoding,import-error,logging-format-interpolation,broad-except,no-self-use,protected-access,abstract-method,consider-using-with,too-many-instance-attributes,too-many-arguments,eval-used,fixme,attribute-defined-outside-init
import os
import logging

from agent.common.system import sysCommand
from agent.domain.base import BaseDomain

logger = logging.getLogger('common')


class Memory(BaseDomain):
    __domain__ = "memory"
    __vm_path__ = "/proc/sys/vm"

    def _set_value(self, param_name:str, param_value):
        # 支持的内存参数
        supported_params = [
            'overcommit_memory',
            'overcommit_ratio',
            'swappiness',
            'dirty_background_ratio',
            'dirty_ratio',
            'dirty_expire_centisecs',
            'dirty_writeback_centisecs',
            'min_free_kbytes',
            'nr_hugepages',
            'transparent_hugepage/enabled'
        ]

        if param_name not in supported_params:
            raise Exception(f"Unsupported memory parameter: {param_name}")

        param_path = os.path.join(self.__vm_path__, param_name.replace('/', os.sep))
        if not os.path.exists(param_path):
            raise Exception(f"Parameter path not found: {param_path}")

        sysCommand(f"echo {param_value} > {param_path}", log=True)
        return param_value

    def _get_value(self, param_name:str):
        # 支持的内存参数
        supported_params = [
            'overcommit_memory',
            'overcommit_ratio',
            'swappiness',
            'dirty_background_ratio',
            'dirty_ratio',
            'dirty_expire_centisecs',
            'dirty_writeback_centisecs',
            'min_free_kbytes',
            'nr_hugepages',
            'transparent_hugepage/enabled'
        ]

        if param_name not in supported_params:
            raise Exception(f"Unsupported memory parameter: {param_name}")

        param_path = os.path.join(self.__vm_path__, param_name.replace('/', os.sep))
        if not os.path.exists(param_path):
            raise Exception(f"Parameter path not found: {param_path}")

        return sysCommand(f"cat {param_path}", log=True)