#!/bin/bash

set -e

echo "开始构建KeenTune RPM包(Anolis 7.9)..."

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
    echo "错误: 未找到python3命令，请先安装python3"
    exit 1
fi

if ! command -v pip3 &> /dev/null; then
    echo "错误: 未找到pip3命令，请先安装python3-pip"
    exit 1
fi

# 创建rpmbuild目录结构
echo "创建rpmbuild目录结构..."
mkdir -p ~/rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

# 准备源码包
echo "准备源码包..."
python3 packup.py auto --spec keentuned_anolis7.spec

# 准备源码包
echo "准备源码包..."
PROJECT_NAME="keentuned"
VERSION=$(grep "Version:" keentuned_anolis7.spec | awk '{print $2}' | tr -d '\n')
RELEASE=$(grep "define alinux_release" keentuned_anolis7.spec | awk '{print $3}' | tr -d '\n')

# 清理旧的构建文件
rm -rf ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}
rm -f ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}.tar.gz

# 复制源码包到SOURCES目录
echo "复制源码包到SOURCES目录..."
SOURCE_TAR="${PROJECT_NAME}-${VERSION}-${RELEASE}.tar.gz"
if [ -f "$SOURCE_TAR" ]; then
    cp "$SOURCE_TAR" ~/rpmbuild/SOURCES/
else
    echo "错误: 找不到源码包 $SOURCE_TAR，请检查packup.py的输出"
    exit 1
fi
cp keentuned_anolis7.spec ~/rpmbuild/SPECS/

# 构建RPM包
echo "构建RPM包..."
cd ~/rpmbuild
rpmbuild -ba SPECS/keentuned_anolis7.spec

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
cp RPMS/${RPM_ARCH}/${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm /Users/a58/trae/keentuned/
cp SRPMS/${PROJECT_NAME}-${VERSION}-${RELEASE}*.src.rpm /Users/a58/trae/keentuned/

# 清理临时文件
rm -rf ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}

echo "RPM包构建完成！"
echo "构建结果:"
ls -la /Users/a58/trae/keentuned/${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm

echo ""
echo "使用以下命令安装:"
echo "sudo yum -y install ./${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm"
