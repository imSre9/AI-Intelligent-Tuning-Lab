# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
class Parameter:
    def __init__(self, param_name: str, dtype: type):
        super().__init__()
        self.param_name = param_name
        self.dtype = dtype
        self.value = None

    def _parseDtype(self, value):
        if self.dtype == "int" or self.dtype == "long":
            return int(value)
        
        if self.dtype == "float":
            return float(value)

        if self.dtype == "str" or self.dtype == "string":
            return str(value)