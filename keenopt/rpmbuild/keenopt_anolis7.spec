%define _build_id_links none
%define alinux_release 1
%define debug_package %{nil}

Name:           keenopt
Version:        3.1.0
Release:        %{alinux_release}%{?dist}
Summary:        KeenTune optimization algorithm library
License:        MulanPSLv2
URL:            https://gitee.com/anolis/keenopt
Source0:        %{name}-%{version}-%{alinux_release}.tar.gz
BuildRoot:      %{_tmppath}/%{name}-%{version}-%{release}-root
BuildArch:      x86_64

BuildRequires:  python36
BuildRequires:  python36-devel
BuildRequires:  python36-setuptools
BuildRequires:  python36-pip

Requires:       python36
Requires:       systemd

# Vendor bundled Python dependencies
Provides:       bundled(python-gpytorch) = 1.10
Provides:       bundled(python-gym) = 0.26.2
Provides:       bundled(python-numpy) = 1.24.2
Provides:       bundled(python-pandas) >= 2.0.0
Provides:       bundled(python-scikit-learn) = 1.2.2
Provides:       bundled(python-scipy) = 1.10.1
Provides:       bundled(python-torch) = 2.0.0

%description
KeenTune Optimizer is an optimization algorithm library for KeenTune.
It provides various optimization strategies and surrogate models for automated tuning.

This package includes vendored Python dependencies (gpytorch, gym, numpy, pandas, scikit-learn, scipy, torch).

%prep
%setup -q -n %{name}-%{version}-%{alinux_release}

%build
python3 setup.py build

%install
rm -rf %{buildroot}

# Install main package
python3 setup.py install --root=%{buildroot}

# Install vendored Python dependencies from vendor directory
if [ -d "vendor" ]; then
    echo "Installing vendored Python dependencies..."
    for pkg_dir in vendor/*/; do
        if [ -d "$pkg_dir" ]; then
            pkg_name=$(basename "$pkg_dir")
            echo "Installing $pkg_name from vendor..."
            # 复制到site-packages
            cp -r "$pkg_dir" %{buildroot}%{python3_sitelib}/
        fi
    done
else
    echo "Warning: vendor directory not found, skipping bundled dependencies..."
fi

# Install systemd service file
mkdir -p %{buildroot}/usr/lib/systemd/system
cp keenopt.service %{buildroot}/usr/lib/systemd/system/

%files
%defattr(-,root,root,-)
%doc README.md LICENSE
%{python3_sitelib}/keenopt/
%{python3_sitelib}/keenopt-*.egg-info
%{python3_sitelib}/gpytorch/
%{python3_sitelib}/gpytorch-*.dist-info/
%{python3_sitelib}/gym/
%{python3_sitelib}/gym-*.dist-info/
%{python3_sitelib}/numpy/
%{python3_sitelib}/numpy-*.dist-info/
%{python3_sitelib}/pandas/
%{python3_sitelib}/pandas-*.dist-info/
%{python3_sitelib}/sklearn/
%{python3_sitelib}/scikit_learn-*.dist-info/
%{python3_sitelib}/scipy/
%{python3_sitelib}/scipy-*.dist-info/
%{python3_sitelib}/torch/
%{python3_sitelib}/torch-*.dist-info/
%config(noreplace) /etc/keentune/keenopt/keenopt.conf
/var/log/keentune/
/usr/lib/systemd/system/keenopt.service

%post
%systemd_post keenopt.service

# Create necessary directories
mkdir -p /var/log/keentune
mkdir -p /etc/keentune/keenopt

# Set proper permissions
chown -R root:root /etc/keentune/keenopt
chmod 644 /etc/keentune/keenopt/keenopt.conf

# Reload systemd configuration
systemctl daemon-reload

%preun
%systemd_preun keenopt.service

%postun
%systemd_postun_with_restart keenopt.service

%clean
rm -rf %{buildroot}

%changelog
* Tue Apr 09 2026 KeenTune Team <keentune@openeuler.org> - 3.1.0-1
- Anolis 7.9 compatible package with vendored Python dependencies
