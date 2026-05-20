#!/bin/bash
set -e

VERSION=1.0.0
BUILD_DIR=$PWD/build
INSTALL_DIR=$BUILD_DIR/benchmark-suite
RPMBUILD_DIR=$HOME/rpmbuild

echo "=========================================="
echo "  Benchmark Suite Builder v$VERSION"
echo "  For Anolis 7.9"
echo "=========================================="

echo "== [1/9] 安装依赖 =="
yum install -y gcc gcc-c++ make git wget tar rpm-build perl numactl-devel libaio-devel chrpath unzip libtool automake luajit-devel 2>&1 | tail -5

echo "== [2/9] 创建目录 =="
rm -rf $BUILD_DIR
mkdir -p $INSTALL_DIR/bin
mkdir -p $INSTALL_DIR/cpu/spec2017
mkdir -p $BUILD_DIR/src

cd $BUILD_DIR/src

########################################
# STREAM
########################################
echo "== [3/9] 构建 STREAM =="
echo "    复制 stream.c ..."
cp /root/benchmark-suit/stream.c .
echo "    编译 stream ..."
gcc -O3 -fopenmp stream.c -o stream
cp stream $INSTALL_DIR/bin/
echo "    ✓ STREAM 完成"

########################################
# FIO
########################################
echo "== [4/9] 构建 fio 3.19 =="
echo "    复制 fio-3.19.tar.gz ..."
cp /root/benchmark-suit/fio-3.19.tar.gz .
echo "    解压 ..."
tar xf fio-3.19.tar.gz
cd fio-3.19
echo "    编译 fio (可能需要几分钟) ..."
make -j$(nproc) 2>&1 | tail -5
cp fio $INSTALL_DIR/bin/
cd ..
echo "    ✓ fio 完成"

########################################
# iperf3
########################################
echo "== [5/9] 构建 iperf3 3.19.1 =="
echo "    复制 iperf-3.19.1.tar.gz ..."
cp /root/benchmark-suit/iperf-3.19.1.tar.gz .
echo "    解压 ..."
tar xf iperf-3.19.1.tar.gz
cd iperf-3.19.1
echo "    配置 ..."
./configure --quiet --disable-rpath 2>&1 | tail -3
echo "    编译 iperf3 (可能需要几分钟) ..."
make -j$(nproc) 2>&1 | tail -5
# 复制实际的二进制文件
cp src/.libs/iperf3 $INSTALL_DIR/bin/
# 复制库文件
cp src/.libs/libiperf.so* $INSTALL_DIR/bin/ 2>/dev/null || echo "    ⚠ 复制 libiperf 库文件失败"
# 移除 rpath
chrpath -d $INSTALL_DIR/bin/iperf3 2>/dev/null || echo "    ⚠ 移除 iperf3 rpath 失败"
# 添加执行权限
chmod +x $INSTALL_DIR/bin/iperf3 2>/dev/null || echo "    ⚠ iperf3 添加执行权限失败"
cd ..
echo "    ✓ iperf3 完成"

########################################
# wrk
########################################
echo "== [6/9] 构建 wrk =="
echo "    复制 wrk 目录 ..."
cp -r /root/benchmark-suit/wrk .
cd wrk
echo "    编译 wrk ..."
make -j$(nproc) 2>&1 | tail -5
cp wrk $INSTALL_DIR/bin/
cd ..
echo "    ✓ wrk 完成"

########################################
# stress
########################################
echo "== [7/9] 构建 stress 1.0.4 =="
echo "    复制 stress-1.0.4.zip ..."
cp /root/benchmark-suit/stress-1.0.4.zip .
echo "    解压 ..."
unzip -q stress-1.0.4.zip
cd stress-1.0.4
if [ -f configure ]; then
    echo "    运行 configure ..."
    chmod +x configure
    ./configure --quiet 2>&1 | tail -3
    echo "    编译 stress ..."
    make -j$(nproc) 2>&1 | tail -3
    cp src/stress $INSTALL_DIR/bin/
elif [ -f stress.c ]; then
    echo "    编译 stress ..."
    gcc -O2 -o stress stress.c 2>&1 | tail -3
    cp stress $INSTALL_DIR/bin/
else
    echo "    查找源文件目录 ..."
    SRC_DIR=$(find . -name "stress.c" -type f | head -1 | xargs dirname)
    cd $SRC_DIR
    gcc -O2 -o stress stress.c 2>&1 | tail -3
    cp stress $INSTALL_DIR/bin/
fi
cd ..
echo "    ✓ stress 完成"

########################################
# UnixBench
########################################
echo "== [8/9] 构建 UnixBench =="
echo "    复制 byte-unixbench 目录 ..."
cp -r /root/benchmark-suit/byte-unixbench UnixBench
cd UnixBench/UnixBench
echo "    编译 UnixBench ..."
make 2>&1 | tail -5
cd ../..
cp -r UnixBench $INSTALL_DIR/bin/unixbench
echo "    ✓ UnixBench 完成"

########################################
# MLC (下载官方二进制)
########################################
echo "== [8.5/9] 复制 MLC v3.9a =="
echo "    复制 mlc_v3.9a.tgz ..."
cp /root/benchmark-suit/mlc_v3.9a.tgz mlc.tgz
if [ -f mlc.tgz ]; then
    echo "    解压 MLC ..."
    tar xf mlc.tgz
    cp -r Linux/* $INSTALL_DIR/bin/ 2>/dev/null || echo "    ⚠ MLC 复制失败"
    chmod +x $INSTALL_DIR/bin/mlc 2>/dev/null || echo "    ⚠ MLC 添加执行权限失败"
    echo "    ✓ MLC 完成"
else
    echo "    ⚠ MLC 跳过"
fi

########################################
# memtester
########################################
echo "== [8.6/9] 构建 memtester =="
echo "    复制 memtester-master.zip ..."
cp /root/benchmark-suit/memtester-master.zip .
echo "    解压 ..."
unzip -q memtester-master.zip
cd memtester-master
echo "    编译 memtester ..."
make -j$(nproc) 2>&1 | tail -5
cp memtester $INSTALL_DIR/bin/
chmod +x $INSTALL_DIR/bin/memtester 2>/dev/null || echo "    ⚠ memtester 添加执行权限失败"
cd ..
echo "    ✓ memtester 完成"

########################################
# sysbench
########################################
echo "== [8.7/9] 配置 sysbench 依赖 =="
echo "    sysbench 将作为 RPM 依赖安装"
echo "    ✓ sysbench 依赖配置完成"

########################################
# stressapptest
########################################
echo "== [8.9/9] 构建 stressapptest =="
echo "    复制 stressapptest.zip ..."
cp /root/benchmark-suit/stressapptest.zip .
echo "    解压 ..."
unzip -q stressapptest.zip
STRESSAPP_DIR=$(find . -maxdepth 1 -type d -name "stressapptest*" | head -1)
cd "$STRESSAPP_DIR"
if [ -f configure ]; then
    echo "    运行 configure ..."
    chmod +x configure
    ./configure --quiet 2>&1 | tail -3
    echo "    编译 stressapptest ..."
    make -j$(nproc) 2>&1 | tail -5
elif [ -f Makefile ]; then
    echo "    编译 stressapptest ..."
    make -j$(nproc) 2>&1 | tail -5
else
    echo "    查找源文件目录 ..."
    SRC_DIR=$(find . -name "*.c" -type f | head -1 | xargs dirname)
    cd "$SRC_DIR"
    make 2>&1 | tail -5
fi
cp stressapptest $INSTALL_DIR/bin/ 2>/dev/null || cp src/stressapptest $INSTALL_DIR/bin/ 2>/dev/null || echo "    ⚠ stressapptest 复制失败"
chmod +x $INSTALL_DIR/bin/stressapptest 2>/dev/null || echo "    ⚠ stressapptest 添加执行权限失败"
cd ..
echo "    ✓ stressapptest 完成"

########################################
# VERSION 文件
########################################
echo "== 写入版本信息 =="
cat <<EOF > $INSTALL_DIR/VERSION
benchmark-suite $VERSION
fio: 3.19
iperf3: 3.19.1
stress: 1.0.4
wrk: git
sysbench: master
memtester: master
stressapptest: master
EOF

########################################
# SPEC 占位
########################################
echo "SPEC CPU 2017 not included. Install manually." > $INSTALL_DIR/cpu/spec2017/README

########################################
# 打包 tar
########################################
echo "== [11/11] 打包源码 =="
cd $BUILD_DIR
tar czf benchmark-suite.tar.gz benchmark-suite
echo "    ✓ 打包完成: benchmark-suite.tar.gz"

########################################
# 准备 rpmbuild
########################################
echo "== 准备 RPM 构建环境 =="
rpmdev-setuptree 2>/dev/null || mkdir -p $RPMBUILD_DIR/{SOURCES,SPECS,RPMS,SRPMS,BUILD,BUILDROOT}
cp benchmark-suite.tar.gz $RPMBUILD_DIR/SOURCES/
echo "    ✓ RPM 环境准备完成"

########################################
# 写 spec 文件
########################################
cat <<'EOF' > $RPMBUILD_DIR/SPECS/benchmark-suite.spec
Name:           benchmark-suite
Version:        1.0.0
Release:        1%{?dist}
Summary:        Prebuilt benchmark tools suite

License:        GPLv2 and others
BuildArch:      x86_64

Source0:        benchmark-suite.tar.gz

Requires:       sysbench
Requires:       nss-softokn-freebl
Requires:       glibc
Requires:       libgcc
Requires:       numactl
Requires:       libstdc++
Requires:       libstdc++-devel
Requires:       glibc-devel
Requires:       glibc-utils
Requires:       zlib-devel
Requires:       hwloc
Requires:       hwloc-gui
Requires:       libhugetlbfs-utils
Requires:       python3
Requires:       python3-devel

%description
Prebuilt benchmark tools, ready to use without compilation.

%prep
%setup -q -n benchmark-suite

%build
# nothing

%install
mkdir -p %{buildroot}/opt
cp -r . %{buildroot}/opt/benchmark-suite/

mkdir -p %{buildroot}/etc/profile.d
cat <<EOF2 > %{buildroot}/etc/profile.d/benchmark-suite.sh
export PATH=/opt/benchmark-suite/bin:\$PATH
export LD_LIBRARY_PATH=/opt/benchmark-suite/bin:\$LD_LIBRARY_PATH
EOF2

mkdir -p %{buildroot}/usr/bin
for cmd in fio iperf3 stream wrk stress memtester stressapptest mlc; do
    cat <<EOFW > %{buildroot}/usr/bin/\$cmd
#!/bin/bash
if [ -z "\$BENCHMARK_SUITE_LOADED" ]; then
    export BENCHMARK_SUITE_LOADED=1
    source /etc/profile.d/benchmark-suite.sh 2>/dev/null || true
fi
exec /opt/benchmark-suite/bin/\$cmd "\$@"
EOFW
    chmod +x %{buildroot}/usr/bin/\$cmd
done

%post
pip3.6 install cpuid \
    --index-url http://pip.58dns.org/simple \
    --trusted-host pip.58dns.org || echo "Warning: Failed to install cpuid"

%files
/opt/benchmark-suite
/etc/profile.d/benchmark-suite.sh
/usr/bin/fio
/usr/bin/iperf3
/usr/bin/stream
/usr/bin/wrk
/usr/bin/stress
/usr/bin/memtester
/usr/bin/stressapptest
/usr/bin/mlc

%changelog
* Thu Apr 16 2026 auto build
- initial package
EOF

########################################
# 构建 RPM
########################################
echo "== 构建 RPM =="
rpmbuild -ba $RPMBUILD_DIR/SPECS/benchmark-suite.spec 2>&1 | tail -10

echo ""
echo "=========================================="
echo "  构建完成！"
echo "  适用于 Anolis 7.9 的包已生成"
echo "=========================================="
echo "RPM 输出路径："
ls -lh $RPMBUILD_DIR/RPMS/x86_64/ 2>/dev/null || echo "RPM 构建可能失败，请检查错误信息"
