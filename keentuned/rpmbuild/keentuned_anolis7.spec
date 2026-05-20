%define _build_id_links none
%define alinux_release 1
%define debug_package %{nil}

Name:           keentuned
Version:        3.1.0
Release:        %{alinux_release}%{?dist}
Summary:        KeenTune core component
License:        MulanPSLv2
URL:            https://gitee.com/anolis/keentuned
Source0:        %{name}-%{version}-%{alinux_release}.tar.gz
BuildRoot:      %{_tmppath}/%{name}-%{version}-%{release}-root
BuildArch:      x86_64

BuildRequires:  golang
BuildRequires:  python36
BuildRequires:  python36-devel
BuildRequires:  python36-setuptools
BuildRequires:  python36-pip

Requires:       python36
Requires:       systemd
Requires:       dbus
Requires:       dbus-x11

%description
KeenTune is an intelligent system performance tuning tool that automatically optimizes system parameters for different application scenarios.
This package includes the core component of KeenTune, which provides the main functionality for performance tuning.

%prep
%setup -q -n %{name}-%{version}-%{alinux_release}

%build
# Build Go binaries
echo "Building Go binaries..."
go mod vendor
make all

%install
rm -rf %{buildroot}

# Install main package
echo "Installing main package..."
make install DESTDIR=%{buildroot}

%files
%defattr(-,root,root,-)
%doc README.md LICENSE
/usr/bin/keentune
/usr/bin/keentuned
%config(noreplace) /etc/keentune/keentuned/keentuned.conf
/etc/keentune/keentuned/examples/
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
* Tue Apr 08 2025 KeenTune Team <keentune@openeuler.org> - 3.1.0-1
- Anolis 7.9 compatible package
