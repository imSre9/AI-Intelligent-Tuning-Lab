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
BuildRequires:  python3-pip

Requires:       python3
Requires:       python3-devel
Requires:       systemd

# Vendor bundled Python dependencies
Provides:       bundled(python-tornado) = 6.1
Provides:       bundled(python-requests) >= 2.28.1
Provides:       bundled(python-numpy) >= 1.24
Provides:       bundled(python-xgboost) >= 1.7.5
Provides:       bundled(python-POAP)
Provides:       bundled(python-pySOT) = 0.3.3
Provides:       bundled(python-scikit-learn) >= 1.2.2
Provides:       bundled(python-ultraopt) = 0.1.1
Provides:       bundled(python-hyperopt) = 0.2.5
Provides:       bundled(python-shap)

%description
KeenTune brain unit for AI-based system tuning.
This package includes vendored Python dependencies (tornado, requests, numpy, xgboost, POAP, pySOT, scikit-learn, ultraopt, hyperopt, shap).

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
%{python3_sitelib}/numpy/
%{python3_sitelib}/numpy-*.dist-info/
%{python3_sitelib}/xgboost/
%{python3_sitelib}/xgboost-*.dist-info/
%{python3_sitelib}/poap/
%{python3_sitelib}/POAP-*.dist-info/
%{python3_sitelib}/pySOT/
%{python3_sitelib}/pySOT-*.dist-info/
%{python3_sitelib}/sklearn/
%{python3_sitelib}/scikit_learn-*.dist-info/
%{python3_sitelib}/joblib/
%{python3_sitelib}/joblib-*.dist-info/
%{python3_sitelib}/threadpoolctl/
%{python3_sitelib}/threadpoolctl-*.dist-info/
%{python3_sitelib}/scipy/
%{python3_sitelib}/scipy-*.dist-info/
%{python3_sitelib}/ultraopt/
%{python3_sitelib}/ultraopt-*.dist-info/
%{python3_sitelib}/hyperopt/
%{python3_sitelib}/hyperopt-*.dist-info/
%{python3_sitelib}/shap/
%{python3_sitelib}/shap-*.dist-info/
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
- Anolis 8.8 compatible package with vendored Python dependencies
