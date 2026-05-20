%define _build_id_links none
%define alinux_release 1
%define debug_package %{nil}

Name:           keentuned
Version:        3.1.0
Release:        %{alinux_release}%{?dist}
Summary:        A system performance tuning tool
License:        MulanPSL-2.0
URL:            https://github.com/openeuler-mirror/keentuned
Source0:        %{name}-%{version}-%{alinux_release}.tar.gz
BuildRoot:      %{_tmppath}/%{name}-%{version}-%{release}-root

BuildRequires:  go
BuildRequires:  python36
BuildRequires:  python36-devel
BuildRequires:  rust
BuildRequires:  openssl-devel
BuildRequires:  gcc
BuildRequires:  gcc-c++
BuildRequires:  make
BuildRequires:  cmake

Requires:       python36
Requires:       python36-devel
Requires:       rust
Requires:       openssl-devel
Requires:       gcc
Requires:       gcc-c++
Requires:       make
Requires:       cmake
Requires:       systemd
Requires:       dbus
Requires:       dbus-x11
Requires:       python3-pip

%description
KeenTune is an intelligent system performance tuning tool that automatically optimizes system parameters based on workload characteristics.

%prep
%setup -q

%build
go mod vendor
make all

%install
rm -rf %{buildroot}
make install DESTDIR=%{buildroot}

# Python dependencies are specified in Requires section
# They will be installed automatically by yum during package installation

%files
%defattr(-,root,root,-)
%{_bindir}/keentune
%{_bindir}/keentuned
%{_sysconfdir}/keentune/
%{_sysconfdir}/dbus-1/system.d/com.keentuned.conf
%{_unitdir}/keentuned.service
%{_mandir}/man5/keentuned.conf.5*
%{_mandir}/man7/keentune-benchmark.7*
%{_mandir}/man7/keentune-param.7*
%{_mandir}/man7/keentune-profile.7*
%{_mandir}/man8/keentune.8*
%{_mandir}/man8/keentuned.8*
%{_prefix}/share/bash-completion/completions/keentune.bash

%post
# Install Python dependencies using pip3
pip3 install --no-input tornado==6.1
pip3 install --no-input pynginxconfig
pip3 install --no-input numpy==1.19.5
pip3 install --no-input POAP==0.1.26
pip3 install --no-input hyperopt==0.2.5
pip3 install --no-input ultraopt==0.1.1
pip3 install --no-input requests==2.25.1
pip3 install --no-input pySOT==0.3.3
pip3 install --no-input scikit_learn==0.24.2
pip3 install --no-input shap==0.35.0
pip3 install --no-input xgboost
pip3 install --no-input torch
pip3 install --no-input gpytorch

%systemd_post keentuned.service
if [ -f "%{_prefix}/lib/systemd/system/keentuned.service" ]; then
    systemctl enable keentuned.service || :
    systemctl start keentuned.service || :
fi

%preun
%systemd_preun keentuned.service

%postun 
%systemd_postun_with_restart keentuned.service

%clean
rm -rf %{buildroot}

%changelog
* Sat Jan 31 2026 KeenTune Team <keentune@openeuler.org> - 3.1.0-1
- Initial package for KeenTune 3.1.0
- CentOS 7.3 compatible version
