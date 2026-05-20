%define _build_id_links none
%define centos_release 1
%define debug_package %{nil}

Name:           keenopt
Version:        3.1.0
Release:        %{centos_release}%{?dist}
Summary:        KeenTune optimization algorithm library
License:        MulanPSLv2
URL:            https://gitee.com/anolis/keenopt.git
Source0:        %{name}-%{version}-%{centos_release}.tar.gz
BuildRoot:      %{_tmppath}/%{name}-%{version}-%{release}-root
BuildArch:      noarch

BuildRequires:  python36
BuildRequires:  python36-devel
BuildRequires:  python3-setuptools

Requires:       python36
Requires:       python36-devel
Requires:       systemd

%description
KeenOpt - KeenTune optimization algorithm library, providing various optimization algorithms for tuning parameters.

%prep
%setup -q -n %{name}-%{version}-%{centos_release}

%build
python3 setup.py build

%install
rm -rf %{buildroot}
python3 setup.py install --root=%{buildroot}

# Install systemd service file
mkdir -p %{buildroot}/usr/lib/systemd/system
cp keenopt.service %{buildroot}/usr/lib/systemd/system/

%files
%defattr(-,root,root,-)
%doc README.md LICENSE
%{python3_sitelib}/keenopt/
%{python3_sitelib}/keenopt-*.egg-info
%config(noreplace) /etc/keentune/keenopt/keenopt.conf
/var/log/keentune/
/usr/lib/systemd/system/keenopt.service

%post
%systemd_post keenopt.service

# Install Python dependencies using pip3
pip3 install --no-input torch
pip3 install --no-input gpytorch

# Create necessary directories
mkdir -p /var/log/keentune

# Set proper permissions
chown -R root:root /etc/keentune/keenopt
chmod 644 /etc/keentune/keenopt/keenopt.conf

# Reload systemd configuration
systemctl daemon-reload

# Don't enable or start service
# keenopt is a library, not a service

%preun
%systemd_preun keenopt.service

%postun
%systemd_postun_with_restart keenopt.service

%clean
rm -rf %{buildroot}

%changelog
* Mon Apr 10 2026 KeenTune Team <keentune@openeuler.org> - 3.1.0-1
- Initial package for KeenTune Optimizer 3.1.0 for CentOS 7.3
