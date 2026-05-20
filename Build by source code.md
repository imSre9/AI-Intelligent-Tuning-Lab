# Build by Source Code

## Step 1. 安装依赖项

### KeenTuned 编译安装依赖项

#### Go 编译器安装

```bash
cd /usr/local
wget https://mirrors.aliyun.com/golang/go1.21.6.linux-amd64.tar.gz
tar xf go1.21.6.linux-amd64.tar.gz
ls /usr/local/go/bin/go
```

#### 配置环境变量

```bash
vi /etc/profile
# 追加以下内容：
export GOROOT=/usr/local/go
export PATH=$GOROOT/bin:$PATH
source /etc/profile
hash -r
```

#### 验证 Go 编译器

```bash
[root(dingning07)@tjtxvm25-220-70 local]# which go
/usr/local/go/bin/go
[root(dingning07)@tjtxvm25-220-70 local]# go version
go version go1.21.6 linux/amd64
```

#### 配置 Go 代理

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

### KeenTune-Brain 运行依赖项

```bash
yum install python36 python36-devel rust openssl-devel

pip3 install --upgrade pip
pip3 install tornado==6.1
pip3 install pynginxconfig
pip3 install numpy==1.19.5
pip3 install POAP==0.1.26
pip3 install hyperopt==0.2.5
pip3 install ultraopt==0.1.1
pip3 install requests==2.25.1
pip3 install pySOT==0.3.3
pip3 install scikit_learn==0.24.2
pip3 install shap
pip3 install xgboost
```

#### 安装 Python 3.10

```bash
cd /usr/local/src
wget https://www.python.org/ftp/python/3.10.13/Python-3.10.13.tgz
tar xf Python-3.10.13.tgz
cd Python-3.10.13
./configure --enable-optimizations --prefix=/usr/local/python3.10
make -j$(nproc)
make altinstall

# 配置 PATH
export PATH=/usr/local/python3.10/bin:$PATH
python3.10 -V
pip3.10 -V
```

#### 解决 gcc 相关错误

如果安装 `shap` 和 `xgboost` 时报告 gcc 相关错误，使用以下步骤解决：

```bash
yum install gcc gcc-c++ make cmake
pip3 install xgboost
pip3 install shap==0.35.0
```

### KeenTune-Target 运行依赖项

```bash
pip3 install tornado==6.1
pip3 install pynginxconfig
```

#### 安装 Python 3.10

```bash
cd /usr/local/src
wget https://www.python.org/ftp/python/3.10.13/Python-3.10.13.tgz
tar xf Python-3.10.13.tgz
cd Python-3.10.13
./configure --enable-optimizations --prefix=/usr/local/python3.10
make -j$(nproc)
make altinstall

# 配置 PATH
export PATH=/usr/local/python3.10/bin:$PATH
python3.10 -V
pip3.10 -V
```

### KeenTune-Bench 运行依赖项

```bash
pip3 install tornado==6.1
```

---

## Step 2. Build KeenTune-daemon

```bash
git clone https://gitee.com/anolis/keentuned.git
cd keentuned/
sh misc/install.sh

# 启动
systemctl start keentuned
```

---

## Step 3. Build KeenTune-target

```bash
git clone https://gitee.com/anolis/keentune_target.git
cd keentune_target/
pip3 install setuptools
python3 setup.py install
pip3.10 install -r requirements.txt
```

### Systemd 管理

```bash
cp keentune-target.service /usr/lib/systemd/system/

# 找到安装好的 keentune-target
which keentune-target
ls -l /usr/local/bin/keentune-target

# 假设输出是 /usr/local/bin/keentune-target，修改 systemd 文件
vi /usr/lib/systemd/system/keentune-target.service
# 把：
# ExecStart=/usr/bin/keentune-target
# 改为：
# ExecStart=/usr/local/bin/keentune-target

# 保存，重新加载 systemd：
systemctl daemon-reload
systemctl start keentune-target
systemctl status keentune-target
```

---

## Step 4. Build KeenTune-bench

```bash
git clone https://gitee.com/anolis/keentune_bench.git
cd keentune_bench/
pip3 install setuptools
python3 setup.py install
pip3.10 install -r requirements.txt
```

### Systemd 管理

```bash
cp keentune-bench.service /usr/lib/systemd/system/

# 找到安装好的 keentune-bench
which keentune-bench
# /usr/local/bin/keentune-bench

vi /usr/lib/systemd/system/keentune-bench.service
ExecStart=/usr/local/bin/keentune-bench

systemctl daemon-reload
systemctl start keentune-bench
systemctl status keentune-bench
```

---

## Step 5. Build KeenTune-brain

```bash
git clone https://gitee.com/anolis/keentune_brain.git
cd keentune_brain/
pip3 install setuptools
python3 setup.py install
pip3.10 install -r requirements.txt
```

### Systemd 管理

```bash
cp keentune-brain.service /usr/lib/systemd/system/

# 找到安装好的 keentune-brain
which keentune-brain
# /usr/local/bin/keentune-brain

vi /usr/lib/systemd/system/keentune-brain.service
ExecStart=/usr/local/bin/keentune-brain

systemctl daemon-reload
systemctl start keentune-brain
systemctl status keentune-brain
```

---

## Step 6. Build Keenopt

（待补充）