#!/bin/bash

set -e

echo "开始构建KeenTune Target RPM包(Anolis 8.8，使用pip安装依赖)..."

# 检查依赖
echo "检查构建依赖..."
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
PROJECT_NAME="keentune-target"
VERSION=$(grep "Version:" keentune-target_anolis8_pip.spec | awk '{print $2}')
RELEASE=$(grep "define alinux_release" keentune-target_anolis8_pip.spec | awk '{print $3}')

# 清理旧的构建文件
rm -rf ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}
rm -f ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}.tar.gz

# 复制源代码到SOURCES目录
echo "复制源代码到SOURCES目录..."
mkdir -p ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}
cp -r ./* ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}/

cd ~/rpmbuild/SOURCES

# 创建源代码压缩包
echo "创建源代码压缩包..."
tar -czf ${PROJECT_NAME}-${VERSION}-${RELEASE}.tar.gz ${PROJECT_NAME}-${VERSION}-${RELEASE}

# 复制spec文件到SPECS目录
cp ${PROJECT_NAME}-${VERSION}-${RELEASE}/keentune-target_anolis8_pip.spec ~/rpmbuild/SPECS/

# 构建RPM包
echo "构建RPM包..."
cd ~/rpmbuild
topdir="$HOME/rpmbuild"
rpmbuild --define "_topdir $topdir" -ba SPECS/keentune-target_anolis8_pip.spec

# 复制构建好的RPM包到当前目录
echo "复制构建好的RPM包到当前目录..."
mkdir -p rpms
cp RPMS/noarch/${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm rpms/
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
