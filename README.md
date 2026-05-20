# AI-Intelligent-Tuning-Lab

> **学习声明**：本项目是基于 Anolis 开源项目 [KeenTune](https://openanolis.cn/sig/KeenTune) 进行学习和研究的个人项目。原始代码仓库位于 [gitee.com/anolis/keentuned](https://gitee.com/anolis/keentuned)。本项目仅用于学习目的，如需使用正式版本，请访问官方仓库。

---

## 核心模块

KeenTune 由以下核心模块组成：

1. **daemon**：控制模块，负责调度和监控其他模块。用户可以通过它定义需要进行调优的参数及其取值范围，以及指定基准测试脚本。
2. **brain**：集成了多种调优算法，包括 BO、TPE、HORD、BOHB 等，以及包括 Lasso 和 SHAP 在内的参数灵敏度识别算法。
3. **target**：负责应用推荐的参数配置，并维护默认的参数配置值，支持自动调优环境的恢复。
4. **bench**：运行基准测试工具，获取代表应用性能的指标值，并将其返回给 brain 模块。
5. **Keenopt**：优化算法库。

## 交互机制

### 数据流转路径

1. 配置数据：`keentune-ui` → `keentuned` → `keentuned.conf` 文件
2. 调优任务：用户 → `keentune-ui` → `keentuned` → `keentune-brain`
3. 参数配置：`keentune-brain` → `keentune-target` → 目标系统
4. 性能数据：目标系统 → `keentune-bench` → `keentune-brain`
5. 调优结果：`keentune-brain` → `keentuned` → `keentune-ui` → 用户
6. 敏感度分析：`keentune-brain` → `keentuned` → `keentune-ui` → 用户

## 专家知识库

| 配置文件 | 类型 | 优化目标 | 适用测试场景 |
|---------|------|---------|-------------|
| cpu_high_load.conf | basic | 提高 CPU 利用率和响应速度 | CPU 密集型应用性能测试 |
| io_high_throughput.conf | basic | 提高磁盘 I/O 吞吐量 | 存储性能测试、大数据处理测试 |
| mysql_tpcc.conf | basic | 优化 MySQL TPCC 测试性能 | 数据库性能基准测试 |
| net_high_throuput.conf | basic | 提高网络吞吐量 | 网络带宽测试、大流量应用测试 |
| net_low_latency.conf | basic | 降低网络延迟 | 网络延迟测试、实时应用测试 |
| memcached.conf | application | 提高 Memcached 性能 | 缓存服务器性能测试 |
| mysql.conf | application | 提高 MySQL 性能 | 数据库应用性能测试 |
| nginx.conf | application | 提高 Nginx 性能 | 负载均衡性能测试 |
| pgsql.conf | application | 提高 PostgreSQL 性能 | 关系型数据库性能测试 |
| redis.conf | application | 提高 Redis 性能 | 内存数据库性能测试 |
| ecs-guest.conf | ecs | 优化云服务器客户机性能 | 云服务器优化 |
| ecs-performance.conf | ecs | 提供广泛适用的云服务器优化 | 云服务器优化 |
| balanced.conf | tuned | 平衡性能和功耗 | 一般服务器场景测试 |
| latency-performance.conf | tuned | 优化延迟性能 | 针对延迟敏感场景的优化配置 |
| network-latency.conf | tuned | 优化网络延迟 | 针对网络敏感场景的优化配置 |
| powersave.conf | tuned | 优化功耗 | 节能场景的优化配置 |
| throughput-performance.conf | tuned | 优化吞吐量 | 数据密集型场景的优化配置 |
| virtual-guest.conf | tuned | 优化虚拟机客户机性能 | 针对虚拟机环境的优化配置 |
| virtual-host.conf | tuned | 优化虚拟机主机性能 | 针对虚拟化主机的优化配置 |
| default.conf | - | 定义默认配置映射 | 基于操作系统和环境自动选择配置 |

## 自定义调优

### 自定义调优环境

当调优环境不满足需求时，可以自定义调优环境：

- 默认支持对操作系统内核参数 `sysctl`、Nginx 运行参数、MySQL 运行参数等进行 auto-tuning
- 也可以自定义参数域来进行 auto-tuning
- 需要创建以下两个配置文件：
  1. 参数空间配置文件：`parameter.json`
  2. 参数行为定义文件：`domain.py`

### 自定义 Benchmark 工具

当调优压测工具不满足需求时，可以自定义 benchmark 工具：

- 默认支持 `wrk`、`fio`、`iperf`、以及 `tpce` 和 `tpch` 等 benchmark 工具
- 也可以通过开发 benchmark 脚本来自定义 benchmark 进行 auto-tuning
- 需要创建以下两个配置文件：
  1. benchmark 脚本文件：`benchmark.py` 或者 `benchmark.sh`
  2. benchmark 配置文件：`benchmark.json`

### 自定义调优算法

当调优算法不满足需求时，可以自定义添加算法：

- brain 组件中内置了 Random、TPE 和 HORD 三种基础调优算法
- 也可以开发新的算法组件将自定义的算法加入到 KeenTune 中
- 可以参考 Keenopt 的代码，自己实现一个算法组件，加入到 KeenTune 中

## 智能调优算法

| 算法名称 | 算法类型 | 核心特点 | 适用场景 | 优点 | 缺点 |
|---------|---------|---------|---------|------|------|
| Random | 随机搜索 | 实现简单，覆盖面广，作为基准算法 | 初始探索 / 基线对比 | 简单、无假设 | 收敛慢 |
| HORD | 启发式搜索 | 基于历史最优结果进行定向采样，对噪声容忍度高 | 通用场景，默认推荐 | 比 Random 收敛快 | - |
| TPE | 贝叶斯优化 | 基于概率模型的高效搜索，将结果分成 good / bad，构建概率模型，最大化期望改进 | 高精度调优 | - | 模型计算开销较大，对异常值较敏感 |
| LaMCTS | 蒙特卡洛树搜索 | 将参数空间树结构化，使用蒙特卡洛树搜索 + BO | 高维 / 强耦合参数 | 高维参数，参数间强依赖 | 算法复杂度较高 |
| BGCS | 梯度搜索 | BFS + Gradient 思路的混合算法 | 连续参数、复杂依赖 | - | - |

## 敏感参数识别算法

| 算法名称 | 类型 | 核心特点 | 优点 | 缺点 |
|---------|------|---------|------|------|
| Xsen | 集成学习 | 自研，默认 | 综合多模型结果，稳定性较好，对噪声不敏感 | - |
| SHAPKernel | 模型解释 | SHAP 核方法 | - | - |
| XGBTotalGain | 特征重要性 | XGBoost 总增益 | 基于 XGBoost 的特征增益，速度快 | 偏向连续特征 |
| LASSO | 正则回归 | 稀疏特征选择 | 自动压缩无关参数，适合参数多，需要快速筛选 | - |
| MI | 统计方法 | 互信息 | 不依赖模型假设 | 数据噪声大 |
| GP | 高斯过程 | 小样本敏感度 | 对小样本友好 | 规模大时计算昂贵 |

## Benchmark 工具

| 分类 | 工具 | 用途说明 | 配置文件 |
|-----|------|---------|---------|
| 数据库基准测试 | MySQL HTTP 读写测试 | 通过 HTTP 接口进行 MySQL 读写性能评估 | lto_mysql_http_read_write.json / py |
| | MySQL 读写性能测试 | 基于 sysbench 的 MySQL 读写性能测试 | sysbench_mysql_read_write.json / py |
| 系统基准测试 | 网络性能测试 | 基于 iperf 的网络性能测试 | iperf.json |
| | 磁盘 IO 性能测试 | 基于 fio 的磁盘 IO 性能测试 | fio.json |
| | 编译器性能测试 | 用于编译器优化参数调优 | compiler.json |
| HTTP 基准测试 | 长链接 HTTP 测试 | 持久连接 HTTP 性能测试 | wrk_http_long.json / py |
| | 短链接 HTTP 测试 | 短连接 HTTP 性能测试 | wrk_http_short.json / py |
| | 长链接 HTTPS 测试 | 持久连接 HTTPS 性能测试 | wrk_https_long.json / py |
| | 短链接 HTTPS 测试 | 短连接 HTTPS 性能测试 | wrk_https_short.json / py |
| 参数调优专用测试 | 参数调优专用测试 | 面向参数调优场景的专用压力测试 | wrk_parameter_tuning.json / py |

---

## 文件说明

| 文件 | 说明 |
|------|------|
| `keentuned/` | KeenTune 控制模块，负责调度和监控其他模块 |
| `keentune-brain/` | 调优算法模块，集成多种调优和敏感参数识别算法 |
| `keentune-target/` | 参数配置模块，负责应用推荐的参数配置 |
| `keentune-bench/` | 基准测试模块，运行基准测试工具获取性能指标 |
| `keenopt/` | 优化算法库，提供核心优化算法实现 |
| `README.md` | 项目说明文档 |
| `Build by source code.md` | 源码编译构建指南 |
| `Best practices.md` | 最佳实践文档，包含调优案例和建议 |
| `Q&A/Q&A.md` | 常见问题解答 |

---

## 参考资料

- [KeenTune 官方项目](https://openanolis.cn/sig/KeenTune)
- [KeenTune 源码仓库](https://gitee.com/anolis/keentuned)

---

## 免责声明

本项目仅供学习和研究目的使用。使用者必须遵守所在国家和地区的法律法规。作者不对任何未经授权的滥用行为负责。