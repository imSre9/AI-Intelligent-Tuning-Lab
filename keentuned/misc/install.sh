# Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
# SPDX-License-Identifier: MulanPSL-2.0
#!/bin/bash
# keentuned configuration and installation script

# code_home keentuned 代码仓的位置
code_home=$(pwd)
# keentuned_home keentune依赖的配置文件位置
keentuned_home="/etc/keentune/keentuned"

VERSION=3.1.0
LDFLAGS_BASE="-s -w \
             -extldflags '-static' \
             -extldflags '-zrelro' \
             -extldflags '-znow' \
             -extldflags '-ftrapv' \
              -linkmode=external"
# 为了防止引号问题，把-ldflags 放在命令后面，不放在变量里
GOFLAGS="${LDFLAGS_BASE}" 

Check_Exec() {
    if [ $? -ne 0 ]; then
        echo -e "exec [$1] failed"
        exit 1
    fi
}

check_golang_installed() {
    if [ -z "$(which go)" ]; then
        echo "go is not installed, please install go first"
        exit 1
    fi
}

# 1. Copy keentuned Configuration
copy_config() {
    if [ ! -d "$code_home" ]; then
        echo "code_home must be specified"
        exit 1
    else
        echo "code_home is ${code_home}, begin to Compile keentune"
    fi

    if [ ! -d /etc/keentune/keentuned ]; then
        mkdir -p /etc/keentune/keentuned
        Check_Exec "mkdir /etc/keentune/keentuned"
    fi

    /bin/cp $code_home/misc/keentuned.conf -f $keentuned_home
    Check_Exec "cp keentuned.conf"

    /bin/cp $code_home/misc/keentuned.service -f /usr/lib/systemd/system
    Check_Exec "cp keentuned.service"


    /bin/cp $code_home/misc/keentune.bash /usr/share/bash-completion/completions/
    Check_Exec "cp completions_keentune.bash"

    /bin/cp -rf $code_home/misc/dbus.conf  /etc/dbus-1/system.d/com.keentuned.conf
    Check_Exec "cp dbus.conf"

    /bin/cp -rf $code_home/misc/examples/. $keentuned_home
    if [ $? -ne 0 ]; then
        cp -rf $code_home/misc/examples/. $keentuned_home
        Check_Exec "cp -rf examples to keentune home"
    fi
}

#2. set go env
set_go_env() {
    go env -w GO111MODULE=on
    go env -w GOPROXY=https://goproxy.cn,direct

    echo "Step1. Complete environment configuration"
}

#3. go install
exec_go_install() {    
    version_string=$(go version)
    # parse version string like "go version go1.XX.YY ..." as XX
    version_number=$(echo "$version_string" | awk '{print $3}' | cut -d. -f2)
    cd $code_home
    cd daemon
    
    # check go version >= 18
    # -buildvcs=false is used to avoid the error: "Use -buildvcs=false to disable VCS stamping" go 1.18 or higher
    if [ "$version_number" -ge 18 ]; then
        go install -ldflags "${GOFLAGS}" -buildvcs=false . 
        Check_Exec "install keentune service"
        go install -ldflags "$GOFLAGS" -buildvcs=false ../cli
        Check_Exec "install keentune cli"
    else
        go install -ldflags "${GOFLAGS}" .
        Check_Exec "install keentune service"
        go install -ldflags "${GOFLAGS}" ../cli
        Check_Exec "install keentune cli"
    fi

    go_path=$(go env | grep -i "GOPATH" | awk -F'"' '{print$2}')
    if [ -z "$go_path" ]; then
        # adapt to go1.21 and higher versions
        go_path=$(go env | grep -i "GOPATH" | awk -F''\''' '{print$2}')
    fi

    # move keentuned to /usr/bin
    if [ -f ${go_path}/bin/daemon ]; then
        mv ${go_path}/bin/daemon -f /usr/bin/keentuned
        echo "Step2. Build 'keentuned' daemon successfully"
    else
        echo "daemon not exist"
        exit 1
    fi

    # move keentune to /usr/bin
    if [ -f ${go_path}/bin/cli ]; then
        mv ${go_path}/bin/cli -f /usr/bin/keentune
        echo "Step3. Build 'keentune' command successfully"
    else
        echo "cli not exist"
        exit 1
    fi

    echo "Step4. Welcome to use!"
}

check_golang_installed
copy_config
set_go_env
exec_go_install

