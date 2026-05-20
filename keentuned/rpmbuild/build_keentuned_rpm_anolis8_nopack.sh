#!/bin/bash

set -e

echo "开始构建KeenTune RPM包(Anolis 8.8，构建时下载依赖)..."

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

# 创建rpmbuild目录结构
echo "创建rpmbuild目录结构..."
mkdir -p ~/rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

# 准备源码包
echo "准备源码包..."
PROJECT_NAME="keentuned"
VERSION=$(grep "Version:" keentuned_anolis8_nopack.spec | awk '{print $2}')
RELEASE=$(grep "define alinux_release" keentuned_anolis8_nopack.spec | awk '{print $3}')

# 清理旧的构建文件
rm -rf ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}
rm -f ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}.tar.gz

# 复制源代码到SOURCES目录
echo "复制源代码到SOURCES目录..."
mkdir -p ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}

# 复制项目文件（不包含vendor目录，将在构建时下载）
for item in api cli common daemon modules misc go.mod go.sum Makefile LICENSE README.md keentuned_anolis8_nopack.spec; do
    if [ -e "$item" ]; then
        cp -r "$item" ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}/
    fi
done

cd ~/rpmbuild/SOURCES

# 创建源代码压缩包
echo "创建源代码压缩包..."
tar -czf ${PROJECT_NAME}-${VERSION}-${RELEASE}.tar.gz ${PROJECT_NAME}-${VERSION}-${RELEASE}

# 复制spec文件到SPECS目录
cp ${PROJECT_NAME}-${VERSION}-${RELEASE}/keentuned_anolis8_nopack.spec ~/rpmbuild/SPECS/

# 构建RPM包
echo "构建RPM包..."
cd ~/rpmbuild
topdir="$HOME/rpmbuild"
rpmbuild --define "_topdir $topdir" -ba SPECS/keentuned_anolis8_nopack.spec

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
mkdir -p rpms
cp RPMS/${RPM_ARCH}/${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm rpms/ 2>/dev/null || cp RPMS/x86_64/${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm rpms/
cp SRPMS/${PROJECT_NAME}-${VERSION}-${RELEASE}*.src.rpm rpms/

# 清理临时文件
rm -rf ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}

# 显示结果
echo ""
echo "RPM包构建完成！"
echo "构建结果位于: $(pwd)/rpms/"
ls -la rpms/

echo ""
echo "使用以下命令安装:"
echo "sudo dnf -y install ./rpms/${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm"

echo ""
echo "构建脚本执行完成！"
