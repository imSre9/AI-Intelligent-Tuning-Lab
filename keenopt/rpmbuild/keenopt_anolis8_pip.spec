%define _build_id_links none
%define alinux_release 1
%define debug_package %{nil}

Name:           keenopt
Version:        3.1.0
Release:        %{alinux_release}%{?dist}
Summary:        KeenTune optimization algorithm library

License:        MulanPSL-2.0
URL:            https://gitee.com/anolis/keenopt
Source0:        %{name}-%{version}-%{alinux_release}.tar.gz
BuildRoot:      %{_tmppath}/%{name}-%{version}-%{release}-root

BuildArch:      noarch
BuildRequires:  python3-devel
BuildRequires:  python3-setuptools
BuildRequires:  systemd

Requires:       python3
Requires:       python3-devel
Requires:       python3-pip
Requires:       systemd

%description
KeenTune Optimizer is an optimization algorithm library for KeenTune.
It provides various optimization strategies and surrogate models for automated tuning.
Dependencies will be installed via pip3 during package installation.

%prep
%setup -q -n %{name}-%{version}-%{alinux_release}

%build
python3 setup.py build

%install
rm -rf %{buildroot}

# Install main package
python3 setup.py install --root=%{buildroot}

# Install systemd service file
mkdir -p %{buildroot}%{_unitdir}
install -m 0644 keenopt.service %{buildroot}%{_unitdir}/

%post
%systemd_post keenopt.service

# Create necessary directories
mkdir -p /var/log/keentune
mkdir -p /etc/keentune/keenopt

# Set proper permissions
chown -R root:root /etc/keentune/keenopt
chmod 644 /etc/keentune/keenopt/keenopt.conf

# Install Python dependencies using pip3 with custom index and progress display
echo ""
echo "=========================================="
echo "  开始安装 Python 依赖包"
echo "  使用镜像源: http://pip.58dns.org/simple"
echo "=========================================="
echo ""

# 升级 pip 和 setuptools
echo ">>> 正在升级 pip 和 setuptools..."
if pip3 install --upgrade pip setuptools \
    --index-url http://pip.58dns.org/simple \
    --trusted-host pip.58dns.org 2>&1; then
    echo "    ✓ pip 和 setuptools 升级成功"
else
    echo "    ✗ pip 和 setuptools 升级失败，继续安装依赖..."
fi
echo ""

# 定义依赖包数组
deps=(
    "gpytorch==1.6.0"
    "numpy==1.19.5"
    "pandas>=1.1.5"
    "scikit_learn==0.24.2"
    "scipy==1.5.4"
    "torch==1.10.2"
)

total=${#deps[@]}
current=0

# 安装函数，带进度显示
install_dep() {
    local pkg=$1
    local idx=$2
    local total=$3
    local percent=$((idx * 100 / total))
    local bar_len=30
    local filled_len=$((idx * bar_len / total))
    
    # 构建进度条
    local bar=""
    for ((i=0; i<filled_len; i++)); do
        bar="${bar}#"
    done
    for ((i=filled_len; i<bar_len; i++)); do
        bar="${bar}-"
    done
    
    echo ""
    echo "[${bar}] ${percent}% (${idx}/${total})"
    echo ">>> 正在安装: ${pkg}"
    echo ""
    
    if timeout 300 pip3 install --no-input --timeout 60 \
        --index-url http://pip.58dns.org/simple \
        --trusted-host pip.58dns.org \
        "${pkg}" 2>&1; then
        echo "    ✓ ${pkg} 安装成功"
        return 0
    else
        echo "    ✗ ${pkg} 安装失败"
        return 1
    fi
}

# 安装所有依赖
failed_deps=""
for dep in "${deps[@]}"; do
    ((current++))
    if ! install_dep "${dep}" ${current} ${total}; then
        failed_deps="${failed_deps} ${dep}"
    fi
done

# 显示最终进度
echo ""
echo "[################################] 100% (${total}/${total})"
echo ""
echo "=========================================="
if [ -z "${failed_deps}" ]; then
    echo "  Python 依赖安装完成！"
    echo "  所有 ${total} 个包安装成功"
else
    echo "  Python 依赖安装完成"
    echo "  失败包: ${failed_deps}"
fi
echo "=========================================="
echo ""

# Reload systemd configuration
systemctl daemon-reload

%preun
%systemd_preun keenopt.service

%postun
%systemd_postun_with_restart keenopt.service

%clean
rm -rf %{buildroot}

%files
%defattr(-,root,root,-)
%doc README.md LICENSE
%{python3_sitelib}/keenopt/
%{python3_sitelib}/keenopt-%{version}-py*.egg-info/
%{_unitdir}/keenopt.service
%config(noreplace) /etc/keentune/keenopt/keenopt.conf
%dir /var/log/keentune

%changelog
* Tue Apr 09 2026 KeenTune Team <keentune@openeuler.org> - 3.1.0-1
- Anolis 8.8 package with pip3 dependency installation from custom index with progress display
