%define _build_id_links none
%define alinux_release 1
%define debug_package %{nil}

Name:           keentune-target
Version:        3.1.0
Release:        %{alinux_release}%{?dist}
Summary:        KeenTune target unit

License:        MulanPSL-2.0
URL:            https://gitee.com/anolis/keentune_target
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
KeenTune-target is the optimization setting component, which is the only component of KeenTune that needs to be deployed in business environments. It is used to set optimized settings in dynamic and static tuning workflows, with operations such as parameter set, get, backup, and rollback.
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
install -m 0644 keentune-target.service %{buildroot}%{_unitdir}/

# Install man pages
mkdir -p %{buildroot}%{_mandir}/man8
mkdir -p %{buildroot}%{_mandir}/man5
mkdir -p %{buildroot}%{_mandir}/man7
install -m 0644 man/keentune-target.8 %{buildroot}%{_mandir}/man8/
install -m 0644 man/keentune-target.conf.5 %{buildroot}%{_mandir}/man5/
install -m 0644 man/keentune-target.domain.7 %{buildroot}%{_mandir}/man7/

%post
%systemd_post keentune-target.service

# Create necessary directories
mkdir -p /var/log/keentune
mkdir -p /var/keentune/target/backup

# Set proper permissions
chown -R root:root /etc/keentune/target
chmod 644 /etc/keentune/target/target.conf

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
    "requests>=2.25.1"
    "pynginxconfig"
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
    
    if timeout 300 pip3.6 install --no-input --timeout 60 \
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
if [ -f "%{_prefix}/lib/systemd/system/keentune-target.service" ]; then
    echo "正在启用和启动 keentune-target 服务..."
    systemctl enable keentune-target.service || :
    systemctl start keentune-target.service || :
    echo "服务启动完成"
fi

%preun
%systemd_preun keentune-target.service

%postun
%systemd_postun_with_restart keentune-target.service

%clean
rm -rf %{buildroot}

%files
%defattr(-,root,root,-)
%doc README.md LICENSE
%{python3_sitelib}/agent/
%{python3_sitelib}/keentune_target-%{version}-py*.egg-info/
%{_bindir}/keentune-target
%{_unitdir}/keentune-target.service
%{_mandir}/man8/keentune-target.8*
%{_mandir}/man5/keentune-target.conf.5*
%{_mandir}/man7/keentune-target.domain.7*
%config(noreplace) /etc/keentune/target/target.conf
%config(noreplace) /etc/keentune/target/configfile.conf
/etc/keentune/target/scripts/erdma.sh
%dir /var/log/keentune
%dir /var/keentune/target/backup

%changelog
* Tue Apr 09 2024 KeenTune Team <keentune@openeuler.org> - 3.1.0-1
- Anolis 7.9 package with pip3 dependency installation from custom index with progress display
