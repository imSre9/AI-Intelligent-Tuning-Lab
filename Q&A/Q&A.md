# Q&A

## 1. KeenTuned 启动失败

### 问题描述

KeenTuned 启动失败，可能与系统中已存在的 `tuned` 服务冲突。

### 冲突原因

`keentuned` 和 `tuned` 都是系统性能调优工具，它们可能会：

- 修改相同的系统参数，导致参数值被相互覆盖
- 产生调优策略冲突，影响系统性能
- 占用相同的系统资源，导致资源竞争

### 解决方案

1. **先停止 tuned 服务**，以避免启动冲突，确保 keentuned 服务能够正常启动和运行。
2. 执行以下命令停止并禁用 tuned 服务：

   ```bash
   systemctl stop tuned.service && systemctl disable tuned.service
   ```

3. 使用以下命令查看服务状态：

   ```bash
   systemctl status keentuned.service
   systemctl status tuned.service
   ```

---

## 2. 缺少 dbus-launch 依赖

### 问题描述

创建调优任务后报错，提示缺少 `dbus-launch` 包。

### 错误原因

该错误是因为系统缺少 `dbus-launch` 可执行文件。`dbus-launch` 是 D-Bus 消息总线系统的启动工具。

- **KeenTuned 使用了 D-Bus 作为进程间通信机制**：从代码中可以看到，keentuned 使用了 `github.com/godbus/dbus/v5` 库来建立 D-Bus 连接（`daemon/main.go#L30`）
- **D-Bus Session Bus 需要 dbus-launch**：查看 `modules/brain.go#L679` 和 `modules/benchgroup.go#L212`，代码中调用了 `dbus.SessionBus()`，这需要 `dbus-launch` 来启动会话总线

### 解决办法

#### Anolis OS 7 系统

运行以下命令安装 `dbus-x11`：

```bash
sudo yum install -y dbus-x11
```

安装完成后，验证 `dbus-launch` 是否可用：

```bash
which dbus-launch
```

#### Anolis OS 8.8 系统

Anolis 8.8 能运行的关键配置：

```bash
DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/0/bus
```

系统会有一个会话总线进程在运行：

```bash
root  685648  ... /usr/bin/dbus-daemon --session --address=systemd: ...
```

**关键说明**：Anolis 8.8 使用 `systemd` 来管理用户会话总线，而不是依赖 `dbus-launch`。

从进程可以看到：

```bash
/usr/bin/dbus-daemon --session --address=systemd: --nofork --nopidfile --systemd-activation
```

这是 `systemd` 用户会话管理的功能，Anolis 8 引入了 `systemd --user` 机制，会自动为每个用户启动会话总线。