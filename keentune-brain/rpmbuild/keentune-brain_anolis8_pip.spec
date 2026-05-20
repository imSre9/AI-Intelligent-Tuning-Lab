%define _build_id_links none
%define alinux_release 1
%define debug_package %{nil}

Name:           keentune-brain
Version:        2.4.1
Release:        %{alinux_release}%{?dist}
Summary:        KeenTune brain unit

License:        MulanPSL-2.0
URL:            https://gitee.com/anolis/keentune_brain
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
KeenTune brain unit for AI-based system tuning.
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
install -m 0644 keentune-brain.service %{buildroot}%{_unitdir}/

# Install man pages
mkdir -p %{buildroot}%{_mandir}/man8
mkdir -p %{buildroot}%{_mandir}/man5
install -m 0644 man/keentune-brain.8 %{buildroot}%{_mandir}/man8/
install -m 0644 man/keentune-brain.conf.5 %{buildroot}%{_mandir}/man5/

%post
%systemd_post keentune-brain.service

# Create necessary directories
mkdir -p /var/log/keentune
mkdir -p /var/keentune/brain/sensi_data
mkdir -p /var/keentune/brain/tuning_data

# Set proper permissions
chown -R root:root /etc/keentune/brain
chmod 644 /etc/keentune/brain/brain.conf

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
    "tornado==6.1"
    "pynginxconfig"
    "numpy==1.19.5"
    "POAP==0.1.26"
    "hyperopt==0.2.5"
    "ultraopt==0.1.1"
    "requests==2.25.1"
    "pySOT==0.3.3"
    "scikit_learn>=0.24.2"
    "shap==0.35.0"
    "xgboost==1.5.2"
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

# Enable and start service after all dependencies are installed
if [ -f "%{_prefix}/lib/systemd/system/keentune-brain.service" ]; then
    echo "正在启用和启动 keentune-brain 服务..."
    systemctl enable keentune-brain.service || :
    systemctl start keentune-brain.service || :
    echo "服务启动完成"
fi

%preun
%systemd_preun keentune-brain.service

%postun
%systemd_postun_with_restart keentune-brain.service

%clean
rm -rf %{buildroot}

%files
%defattr(-,root,root,-)
%doc README.md LICENSE
%{python3_sitelib}/brain/
%{python3_sitelib}/keentune_brain-%{version}-py*.egg-info/
%{_bindir}/keentune-brain
%{_unitdir}/keentune-brain.service
%{_mandir}/man8/keentune-brain.8*
%{_mandir}/man5/keentune-brain.conf.5*
%config(noreplace) /etc/keentune/brain/brain.conf
%dir /var/log/keentune
%dir /var/keentune/brain/sensi_data
%dir /var/keentune/brain/tuning_data

%changelog
* Tue Apr 09 2026 KeenTune Team <keentune@openeuler.org> - 2.4.1-1
- Anolis 8.8 package with pip3 dependency installation from custom index with progress display
