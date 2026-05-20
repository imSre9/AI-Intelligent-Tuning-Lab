# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
from setuptools import setup, find_packages

setup(
    name        = "keenopt",
    version     = "3.1.0",
    description = "KeenTune optimization algorithm library",
    url         = "https://gitee.com/anolis/keenopt.git",
    license     = "MulanPSLv2",
    packages    = find_packages(exclude=["test"]),

    python_requires  = '>=3.6',
    long_description = "",

    classifiers = [
        "Environment:: KeenTune",
        "IntendedAudience :: Information Technology",
        "IntendedAudience :: System Administrators",
        "License :: OSI Approved :: MulanPSLv2",
        "Operating System :: POSIX :: Linux",
        "Intended Audience :: Developers",
        "Programming Language :: Python :: 3.6",
        "ProgrammingLanguage :: Python"
    ],
    data_files  = [
        ("/etc/keentune/keenopt", ["keenopt/keenopt.conf"]),
        ("/var/log/keentune",[])
    ],
)
