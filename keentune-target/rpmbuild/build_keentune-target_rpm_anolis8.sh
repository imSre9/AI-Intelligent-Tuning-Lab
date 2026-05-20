#!/bin/bash

set -e

echo "开始构建KeenTune Target RPM包(Anolis 8.8)..."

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

if ! command -v pip3 &> /dev/null; then
    echo "错误: 未找到pip3命令，请先安装python3-pip"
    exit 1
fi

# 创建rpmbuild目录结构
echo "创建rpmbuild目录结构..."
mkdir -p ~/rpmbuild/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

# 准备源码包
echo "准备源码包..."
PROJECT_NAME="keentune-target"
VERSION=$(grep "Version:" keentune-target_anolis8.spec | awk '{print $2}')
RELEASE=$(grep "define alinux_release" keentune-target_anolis8.spec | awk '{print $3}')

# 清理旧的构建文件
rm -rf ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}
rm -f ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}.tar.gz

# 复制源代码到SOURCES目录
echo "复制源代码到SOURCES目录..."
mkdir -p ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}
cp -r ./* ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}/

# 预下载Python依赖包
echo "预下载Python依赖包..."
cd ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}
mkdir -p vendor

# 下载依赖包（使用超时重试机制）
download_with_retry() {
    local package=$1
    local max_retries=3
    local retry_count=0

    while [ $retry_count -lt $max_retries ]; do
        echo "下载 $package (尝试 $((retry_count + 1))/$max_retries)..."
        if pip3 download --no-deps -d vendor "$package" --timeout 60; then
            echo "成功下载 $package"
            return 0
        fi
        retry_count=$((retry_count + 1))
        echo "下载失败，等待5秒后重试..."
        sleep 5
    done

    echo "错误: 无法下载 $package，已达到最大重试次数"
    return 1
}

# 下载tornado、requests、pynginxconfig及其依赖
download_with_retry "tornado==6.1" || exit 1
download_with_retry "requests>=2.27.1" || exit 1
download_with_retry "pynginxconfig" || exit 1
download_with_retry "urllib3>=1.26.0" || exit 1
download_with_retry "charset-normalizer>=2.0.0" || exit 1
download_with_retry "certifi>=2020.06.20" || exit 1
download_with_retry "idna>=3.0.0" || exit 1

# 解压依赖包到vendor目录
echo "解压Python依赖包..."
cd vendor

# 处理wheel文件
for whl in *.whl; do
    if [ -f "$whl" ]; then
        echo "解压 $whl..."
        unzip -q -o "$whl" -d .
        rm -f "$whl"
    fi
done

# 处理tar.gz文件
for tarball in *.tar.gz; do
    if [ -f "$tarball" ]; then
        echo "处理 $tarball..."
        tar -xzf "$tarball" -C .
        rm -f "$tarball"
        # 进入解压后的目录并构建
        pkg_dir=$(basename "$tarball" .tar.gz)
        if [ -d "$pkg_dir" ]; then
            echo "构建 $pkg_dir..."
            cd "$pkg_dir"
            # 构建包
            python3 setup.py build
            # 复制构建后的文件到vendor目录
            if [ -d "build/lib" ]; then
                echo "复制 $pkg_dir 构建文件..."
                cp -r build/lib/* ..
            fi
            # 检查是否有源码目录直接复制
            for dir in *; do
                if [ -d "$dir" ] && [ "$dir" != "build" ] && [ "$dir" != "__pycache__" ]; then
                    echo "复制 $dir 目录..."
                    cp -r "$dir" ..
                fi
            done
            cd ..
            rm -rf "$pkg_dir"
        fi
    fi
done

# 清理不必要的文件（保留.dist-info以支持pkg_resources）
rm -rf __pycache__

cd ~/rpmbuild/SOURCES

# 创建源代码压缩包
echo "创建源代码压缩包..."
tar -czf ${PROJECT_NAME}-${VERSION}-${RELEASE}.tar.gz ${PROJECT_NAME}-${VERSION}-${RELEASE}

# 复制spec文件到SPECS目录
cp ${PROJECT_NAME}-${VERSION}-${RELEASE}/keentune-target_anolis8.spec ~/rpmbuild/SPECS/

# 构建RPM包
echo "构建RPM包..."
cd ~/rpmbuild
rpmbuild -ba SPECS/keentune-target_anolis8.spec

# 复制构建好的RPM包到当前目录
echo "复制构建好的RPM包到当前目录..."
cp RPMS/x86_64/${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm .
cp SRPMS/${PROJECT_NAME}-${VERSION}-${RELEASE}*.src.rpm .

# 清理临时文件
rm -rf ~/rpmbuild/SOURCES/${PROJECT_NAME}-${VERSION}-${RELEASE}

echo "RPM包构建完成！"
echo "构建结果:"
ls -la ${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm

echo ""
echo "使用以下命令安装:"
echo "sudo dnf -y install ./${PROJECT_NAME}-${VERSION}-${RELEASE}*.rpm"
