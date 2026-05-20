%define _build_id_links none
%define alinux_release 1
%define debug_package %{nil}

Name:           keentune-bench
Version:        2.4.1
Release:        %{alinux_release}%{?dist}
Summary:        KeenTune benchmark controlling component
License:        MulanPSLv2
URL:            https://gitee.com/anolis/keentune_bench
Source0:        %{name}-%{version}-%{alinux_release}.tar.gz
BuildRoot:      %{_tmppath}/%{name}-%{version}-%{release}-root
BuildArch:      x86_64

BuildRequires:  python36
BuildRequires:  python36-devel
BuildRequires:  python36-setuptools
BuildRequires:  python36-pip

Requires:       python36
Requires:       systemd
Requires:       iperf3
Requires:       fio
Requires:       sysbench

# Vendor bundled Python dependencies
Provides:       bundled(python-tornado) = 6.1
Provides:       bundled(python-requests) >= 2.28.1

%description
KeenTune-bench is a benchmark controlling component, which is deployed with benchmark tools.
It is used in dynamic tuning workflows to run benchmark tools and get evaluation metrics.

This package includes vendored Python dependencies (tornado, requests).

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
cp keentune-bench.service %{buildroot}/usr/lib/systemd/system/

# Install man pages
mkdir -p %{buildroot}/usr/share/man/man8
mkdir -p %{buildroot}/usr/share/man/man5
if [ -f "man/keentune-bench.8" ]; then
    cp man/keentune-bench.8 %{buildroot}/usr/share/man/man8/
else
    echo "Warning: man/keentune-bench.8 not found, skipping..."
fi
if [ -f "man/keentune-bench.conf.5" ]; then
    cp man/keentune-bench.conf.5 %{buildroot}/usr/share/man/man5/
else
    echo "Warning: man/keentune-bench.conf.5 not found, skipping..."
fi

%files
%defattr(-,root,root,-)
%doc README.md LICENSE
%{python3_sitelib}/bench/
%{python3_sitelib}/keentune_bench-*.egg-info
%{python3_sitelib}/tornado/
%{python3_sitelib}/tornado-*.dist-info/
%{python3_sitelib}/requests/
%{python3_sitelib}/requests-*.dist-info/
%{python3_sitelib}/urllib3/
%{python3_sitelib}/urllib3-*.dist-info/
%{python3_sitelib}/charset_normalizer/
%{python3_sitelib}/charset_normalizer-*.dist-info/
%{python3_sitelib}/certifi/
%{python3_sitelib}/certifi-*.dist-info/
%{python3_sitelib}/idna/
%{python3_sitelib}/idna-*.dist-info/
%config(noreplace) /etc/keentune/bench/bench.conf
/var/log/keentune/
/var/keentune/bench/scripts/
/usr/bin/keentune-bench
/usr/lib/systemd/system/keentune-bench.service
/usr/share/man/man8/keentune-bench.8*
/usr/share/man/man5/keentune-bench.conf.5*

%post
%systemd_post keentune-bench.service

# Create necessary directories
mkdir -p /var/log/keentune
mkdir -p /var/keentune/bench/scripts

# Set proper permissions
chown -R root:root /etc/keentune/bench
chmod 644 /etc/keentune/bench/bench.conf

# Reload systemd configuration
systemctl daemon-reload

# Enable and start service after all dependencies are installed
if [ -f "/usr/lib/systemd/system/keentune-bench.service" ]; then
    systemctl enable keentune-bench.service || :
    systemctl restart keentune-bench.service || :
fi

%preun
%systemd_preun keentune-bench.service

%postun
%systemd_postun_with_restart keentune-bench.service

%clean
rm -rf %{buildroot}

%changelog
* Tue Apr 08 2025 KeenTune Team <keentune@openeuler.org> - 2.4.1-1
- Anolis 7.9 compatible package with vendored Python dependencies
