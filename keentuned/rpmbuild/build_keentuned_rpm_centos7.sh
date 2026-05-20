#!/bin/bash

set -e

echo "开始构建KeenTune RPM包 (CentOS 7.3)..."

# 检查依赖
echo "检查构建依赖..."
if ! command -v go &> /dev/null; then
    echo "错误: 未找到go命令，请先安装go编译器"
    exit 1
fi

if ! command -v rpmbuild &> /dev/null; then
    echo "错误: 未找到rpmbuild命令，请先安装rpm-build包"
    exit 1
fi

if ! command -v python3 &> /dev/null; then
    echo "错误: 未找到python3命令，请先安装python3包"
    exit 1
fi

if ! command -v pip3 &> /dev/null; then
    echo "错误: 未找到pip3命令，请先安装python3-pip包"
    exit 1
fi

# 创建rpmbuild目录结构
echo "创建rpmbuild目录结构..."
mkdir -p ~/rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

# 准备源码包
echo "准备源码包..."
python3 packup.py auto

# 复制源码包到SOURCES目录
VERSION=$(grep "Version:" keentuned_centos7.spec | awk '{print $2}')
RELEASE=$(grep "define alinux_release" keentuned_centos7.spec | awk '{print $3}')

echo "复制源码包到SOURCES目录..."
cp keentuned-${VERSION}-${RELEASE}.tar.gz ~/rpmbuild/SOURCES/
cp keentuned_centos7.spec ~/rpmbuild/SPECS/

# 构建RPM包
echo "构建RPM包..."
rpmbuild -ba ~/rpmbuild/SPECS/keentuned_centos7.spec

# 检测当前架构
ARCH=$(uname -m)
if [ "$ARCH" = "aarch64" ]; then
    RPM_ARCH="aarch64"
elif [ "$ARCH" = "x86_64" ]; then
    RPM_ARCH="x86_64"
else
    echo "警告: 未知架构 $ARCH，默认使用x86_64"
    RPM_ARCH="x86_64"
fi

# 复制构建好的RPM包到当前目录
echo "复制构建好的RPM包到当前目录..."
cp ~/rpmbuild/RPMS/${RPM_ARCH}/keentuned-${VERSION}-${RELEASE}*.rpm . || cp ~/rpmbuild/RPMS/x86_64/keentuned-${VERSION}-${RELEASE}*.rpm .
cp ~/rpmbuild/SRPMS/keentuned-${VERSION}-${RELEASE}*.src.rpm .

echo "RPM包构建完成！"
echo "构建结果:"
ls -la keentuned-${VERSION}-${RELEASE}*.rpm

echo "\n使用以下命令安装:"
echo "sudo yum -y install ./keentuned-${VERSION}-${RELEASE}*.rpm"
