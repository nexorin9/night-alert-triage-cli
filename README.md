# Night-Alert-Triage-CLI

值夜班告警分级打印工具 - 用状态机+优先级队列将监控系统告警自动分为「可暂缓/观察/须立刻」三级，输出打印清单供信息科夜班工程师使用。

## 30秒 Demo 故事线

信息科夜班工程师值班时，面对监控中心推送的大量告警，往往需要在最短时间内判断：哪些告警必须立刻处理，哪些可以观察，哪些可以暂缓。本工具通过状态机+优先级队列，将混杂的告警日志（Zabbix/Prometheus/syslog/CSV）自动归类分级，输出打印友好的清单，让夜班工程师不用盯着屏幕眯着眼睛看，一目了然知道先处理谁。

## 技术栈

- **Golang (CLI核心)**：主入口、告警解析、状态机、优先级队列、输出格式化
- **Python (批处理)**：数据预处理脚本
- **YAML 配置**：字段映射、优先级矩阵、状态机定义

## 核心模块结构

```
night-alert-triage-cli/
├── cmd/cli/main.go          # CLI 主入口
├── pkg/
│   ├── alerter/             # 告警解析（多格式支持）
│   ├── statemachine/        # BPMN 风格状态机
│   ├── priority/            # 优先级队列处理器
│   ├── output/              # 输出格式化（控制台/打印/文件）
│   └── config/              # YAML 配置加载器
├── scripts/
│   └── preprocess_alerts.py # Python 预处理脚本
├── config/
│   ├── field_mapping.yaml   # 字段映射配置
│   ├── priority_config.yaml # 优先级矩阵配置
│   └── state_machine.yaml   # 状态机定义
├── data/
│   └── sample_alerts.json   # 测试数据
└── docs/
    └── CLI_USAGE.md         # 使用文档
```

## 快速开始

### 安装

```bash
make build
```

### 运行

```bash
# 控制台输出
./bin/night-alert-triage --input data/sample_alerts.json --format json --output console

# 打印格式输出
./bin/night-alert-triage --input data/sample_alerts.json --format json --output print

# CSV 导出
./bin/night-alert-triage --input data/sample_alerts.json --format json --output csv --output-file result.csv

# YAML 导出
./bin/night-alert-triage --input data/sample_alerts.json --format json --output yaml --output-file result.yaml
```

### 配置热加载

```bash
./bin/night-alert-triage --input data/sample_alerts.json --format json --output console --reload
```

## 输出示例

```
============================================
须立刻处理 (Tier 1 - Urgent)
============================================
序号  时间                级别  设备IP         位置     告警名                    分数  处理建议
1    2024-01-15 02:30   CRIT  192.168.1.10  手术室   服务器宕机                9.5   立即联系值班负责人
2    2024-01-15 03:15   CRIT  192.168.1.15  ICU      UPS电量告警               9.0   立即检查主机房
...
============================================
观察 (Tier 2 - Watch)
============================================
序号  时间                级别  设备IP         位置     告警名                    分数  处理建议
5    2024-01-15 01:00   WARN  192.168.2.20  普通病房  网络丢包                  5.5   30分钟内检查
...
============================================
可暂缓 (Tier 3 - Suppress)
============================================
序号  时间                级别  设备IP         位置     告警名                    分数  处理建议
12   2024-01-14 22:00   INFO  192.168.3.30  行政楼   打印机缺纸                 2.5   上班后处理
```

## 配置文件说明

### field_mapping.yaml

定义不同监控系统的字段对齐：

- Zabbix API 格式
- Prometheus Alertmanager 格式
- CSV 格式
- 纯 syslog 格式

### priority_config.yaml

定义优先级矩阵：

- **设备关键性权重（40%）**：服务器10分、网络设备8分、存储7分...
- **科室关联权重（30%）**：手术室/ICU/急诊10分、抢救室8分...
- **时间窗口权重（20%）**：夜班(22:00-06:00)10分、节假日10分...
- **告警级别权重（10%）**：Critical10分、Warning6分、Info3分

输出阈值：>=7分须立刻、4-7分观察、<4分可暂缓

### state_machine.yaml

BPMN 风格状态机定义：

- **状态**：NEW / ACKNOWLEDGED / ESCALATED / SUPPRESSED / RESOLVED
- **事件**：FIRST_OCCURRENCE / ACK / TIMEOUT_NO_ACK / SUPPRESS_BY_RULE / RESOLVE
- **超时回滚**：NEW状态30分钟内无确认，自动升级为ESCALATED
- **抑制规则**：同类告警（相同device_ip+alert_name）5分钟内重复，自动标记SUPPRESSED

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |