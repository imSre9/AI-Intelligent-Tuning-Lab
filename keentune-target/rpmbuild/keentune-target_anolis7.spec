%define _build_id_links none
%define alinux_release 1
%define debug_package %{nil}

Name:           keentune-target
Version:        3.1.0
Release:        %{alinux_release}%{?dist}
Summary:        KeenTune target unit
License:        MulanPSLv2
URL:            https://gitee.com/anolis/keentune_target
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
Provides:       bundled(python-tornado) = 6.1
Provides:       bundled(python-requests) >= 2.28.1
Provides:       bundled(python-pynginxconfig)

%description
KeenTune-target is the optimization setting component, which is the only component of KeenTune that needs to be deployed in business environments. It is used to set optimized settings in dynamic and static tuning workflows, with operations such as parameter set, get, backup, and rollback.

This package includes vendored Python dependencies (tornado, requests, pynginxconfig).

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
    # 使用pip安装vendor目录中的依赖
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
cp keentune-target.service %{buildroot}/usr/lib/systemd/system/

# Install man pages
mkdir -p %{buildroot}/usr/share/man/man8
mkdir -p %{buildroot}/usr/share/man/man5
mkdir -p %{buildroot}/usr/share/man/man7
if [ -f "man/keentune-target.8" ]; then
    cp man/keentune-target.8 %{buildroot}/usr/share/man/man8/
else
    echo "Warning: man/keentune-target.8 not found, skipping..."
fi
if [ -f "man/keentune-target.conf.5" ]; then
    cp man/keentune-target.conf.5 %{buildroot}/usr/share/man/man5/
else
    echo "Warning: man/keentune-target.conf.5 not found, skipping..."
fi
if [ -f "man/keentune-target.domain.7" ]; then
    cp man/keentune-target.domain.7 %{buildroot}/usr/share/man/man7/
else
    echo "Warning: man/keentune-target.domain.7 not found, skipping..."
fi

%files
%defattr(-,root,root,-)
%doc README.md LICENSE
%{python3_sitelib}/agent/
%{python3_sitelib}/keentune_target-*.egg-info
%{python3_sitelib}/tornado/
%{python3_sitelib}/tornado-*.dist-info/
%{python3_sitelib}/requests/
%{python3_sitelib}/requests-*.dist-info/
%{python3_sitelib}/pynginxconfig/
%{python3_sitelib}/pynginxconfig-*.dist-info/
%{python3_sitelib}/urllib3/
%{python3_sitelib}/urllib3-*.dist-info/
%{python3_sitelib}/charset_normalizer/
%{python3_sitelib}/charset_normalizer-*.dist-info/
%{python3_sitelib}/certifi/
%{python3_sitelib}/certifi-*.dist-info/
%{python3_sitelib}/idna/
%{python3_sitelib}/idna-*.dist-info/
%config(noreplace) /etc/keentune/target/target.conf
/var/log/keentune/
/var/keentune/target/backup/
/usr/bin/keentune-target
/usr/lib/systemd/system/keentune-target.service
/usr/share/man/man8/keentune-target.8*
/usr/share/man/man5/keentune-target.conf.5*
/usr/share/man/man7/keentune-target.domain.7*

%post
%systemd_post keentune-target.service

# Create necessary directories
mkdir -p /var/log/keentune
mkdir -p /var/keentune/target/backup

# Set proper permissions
chown -R root:root /etc/keentune/target
chmod 644 /etc/keentune/target/target.conf

# Reload systemd configuration
systemctl daemon-reload

# Enable and start service after all dependencies are installed
if [ -f "/usr/lib/systemd/system/keentune-target.service" ]; then
    systemctl enable keentune-target.service || :
    systemctl restart keentune-target.service || :
fi

%preun
%systemd_preun keentune-target.service

%postun
%systemd_postun_with_restart keentune-target.service

%clean
rm -rf %{buildroot}

%changelog
* Tue Apr 09 2024 KeenTune Team <keentune@openeuler.org> - 3.1.0-1
- Anolis 7.9 compatible package with vendored Python dependencies
