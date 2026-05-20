# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
import unittest
import requests
import json
from common import keentuned_ip, keentuned_port

class TestKeentunedWrite(unittest.TestCase):
    def setUp(self) -> None:
        self.proxies={"http": None, "https": None}
        url = "http://{}:{}/status".format(keentuned_ip, keentuned_port)
        re = requests.get(url, proxies=self.proxies)
        if re.status_code != 200:
            print("ERROR: Can't reach KeenTuned.")
            exit()

    def tearDown(self) -> None:
        pass

    def test_keentuned_server_FUN_write(self):
        url = "http://{}:{}/{}".format(keentuned_ip, keentuned_port, "write")
        data_base = {"name": "aaa.conf",
                "info": "[sysctl]\naaa=1"}

        headers = {"Content-Type": "application/json"}
        
        result = requests.post(url, data=json.dumps(data_base), headers=headers, proxies=self.proxies)
        self.assertEqual(result.status_code, 200)
        self.assertEqual(result.text, '{"suc": true, "msg": "write file \'aaa.conf\' successfully."}')
