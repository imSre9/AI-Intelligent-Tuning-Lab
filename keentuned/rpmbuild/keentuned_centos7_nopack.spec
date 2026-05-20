%define _build_id_links none
%define alinux_release 1
%define debug_package %{nil}

Name:           keentuned
Version:        3.1.0
Release:        %{alinux_release}%{?dist}
Summary:        KeenTune core component
License:        MulanPSLv2
URL:            https://github.com/openeuler-mirror/keentuned
Source0:        %{name}-%{version}-%{alinux_release}.tar.gz
BuildRoot:      %{_tmppath}/%{name}-%{version}-%{release}-root
BuildArch:      x86_64

BuildRequires:  python36
BuildRequires:  systemd

Requires:       python36
Requires:       systemd
Requires:       dbus
Requires:       dbus-x11

%description
KeenTune is an intelligent system performance tuning tool that automatically optimizes system parameters for different application scenarios.
This package includes the core component of KeenTune, which provides the main functionality for performance tuning.
Go dependencies will be downloaded during build time.

%prep
%setup -q -n %{name}-%{version}-%{alinux_release}

%build
echo ""
echo "=========================================="
echo "  开始下载 Go 依赖包"
echo "=========================================="
echo ""

# 设置 Go 环境
export GOPROXY=https://goproxy.cn,direct
export GO111MODULE=on

# 下载 Go 依赖并生成 vendor 目录
echo ">>> 正在下载 Go 依赖..."
if go mod download; then
    echo "    ✓ Go 依赖下载成功"
else
    echo "    ✗ Go 依赖下载失败"
    exit 1
fi

echo ">>> 正在生成 vendor 目录..."
if go mod vendor; then
    echo "    ✓ vendor 目录生成成功"
else
    echo "    ✗ vendor 目录生成失败"
    exit 1
fi

echo ""
echo "=========================================="
echo "  Go 依赖下载完成！"
echo "=========================================="
echo ""

# 构建 Go 二进制文件
echo "Building Go binaries..."
make all

%install
rm -rf %{buildroot}

# Install main package
echo "Installing main package..."
make install DESTDIR=%{buildroot}

# 确保 examples 目录存在
mkdir -p %{buildroot}/etc/keentune/keentuned/examples

%files
%defattr(-,root,root,-)
%doc README.md LICENSE
/usr/bin/keentune
/usr/bin/keentuned
%config(noreplace) /etc/keentune/keentuned/keentuned.conf
/etc/keentune/keentuned/benchmark/
/etc/keentune/keentuned/parameter/
/etc/keentune/keentuned/profile/
/etc/dbus-1/system.d/com.keentuned.conf
/usr/lib/systemd/system/keentuned.service
/usr/share/man/man8/keentune.8*
/usr/share/man/man8/keentuned.8*
/usr/share/man/man5/keentuned.conf.5*
/usr/share/man/man7/keentune-benchmark.7*
/usr/share/man/man7/keentune-param.7*
/usr/share/man/man7/keentune-profile.7*
/usr/share/bash-completion/completions/keentune.bash

%post
%systemd_post keentuned.service

# Create necessary directories
mkdir -p /var/log/keentune

# Set proper permissions
chown -R root:root /etc/keentune/keentuned
chmod 644 /etc/keentune/keentuned/keentuned.conf

# Reload systemd configuration
systemctl daemon-reload

# Enable and start service after all dependencies are installed
if [ -f "/usr/lib/systemd/system/keentuned.service" ]; then
    systemctl enable keentuned.service || :
    systemctl restart keentuned.service || :
fi

%preun
%systemd_preun keentuned.service

%postun
%systemd_postun_with_restart keentuned.service

%clean
rm -rf %{buildroot}

%changelog
* Tue Apr 09 2026 KeenTune Team <keentune@openeuler.org> - 3.1.0-1
- CentOS 7.3 package with Go dependencies downloaded during build time
