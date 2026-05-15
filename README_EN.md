# Night-Alert-Triage-CLI

Night Shift Alert Triage Tool - Uses a state machine + priority queue to automatically classify monitoring system alerts into three tiers: "Can Wait / Observe / Must Handle Immediately", outputting a print-friendly checklist for IT department night shift engineers.

## 30-Second Demo Story

When an IT night shift engineer is on duty, they often need to quickly determine which alerts must be handled immediately, which can be observed, and which can wait - especially when faced with a flood of alerts pushed from the monitoring center. This tool uses a state machine + priority queue to automatically classify mixed alert logs (Zabbix/Prometheus/syslog/CSV) and outputs a print-friendly checklist, so night shift engineers don't have to squint at a screen - they can see at a glance who to handle first.

## Tech Stack

- **Golang (CLI Core)**: Main entry, alert parsing, state machine, priority queue, output formatting
- **Python (Batch Processing)**: Data preprocessing scripts
- **YAML Configuration**: Field mapping, priority matrix, state machine definition

## Core Module Structure

```
night-alert-triage-cli/
├── cmd/cli/main.go          # CLI main entry point
├── pkg/
│   ├── alerter/             # Alert parsing (multi-format support)
│   ├── statemachine/        # BPMN-style state machine
│   ├── priority/            # Priority queue processor
│   ├── output/              # Output formatting (console/print/file)
│   └── config/              # YAML configuration loader
├── scripts/
│   └── preprocess_alerts.py # Python preprocessing script
├── config/
│   ├── field_mapping.yaml   # Field mapping configuration
│   ├── priority_config.yaml # Priority matrix configuration
│   └── state_machine.yaml   # State machine definition
├── data/
│   └── sample_alerts.json   # Test data
└── docs/
    └── CLI_USAGE.md         # Usage documentation
```

## Quick Start

### Installation

```bash
make build
```

### Running

```bash
# Console output
./bin/night-alert-triage --input data/sample_alerts.json --format json --output console

# Print format output
./bin/night-alert-triage --input data/sample_alerts.json --format json --output print

# CSV export
./bin/night-alert-triage --input data/sample_alerts.json --format json --output csv --output-file result.csv

# YAML export
./bin/night-alert-triage --input data/sample_alerts.json --format json --output yaml --output-file result.yaml
```

### Hot Configuration Reload

```bash
./bin/night-alert-triage --input data/sample_alerts.json --format json --output console --reload
```

## Output Example

```
============================================
Must Handle Immediately (Tier 1 - Urgent)
============================================
#   Time                Level  Device IP    Location  Alert Name              Score  Action
1   2024-01-15 02:30    CRIT  192.168.1.10  OR        Server Down              9.5   Contact shift supervisor immediately
2   2024-01-15 03:15    CRIT  192.168.1.15  ICU       UPS Battery Alert        9.0   Check main server room immediately
...
============================================
Observe (Tier 2 - Watch)
============================================
#   Time                Level  Device IP    Location  Alert Name              Score  Action
5   2024-01-15 01:00    WARN  192.168.2.20  General Ward Network Packet Loss       5.5   Check within 30 minutes
...
============================================
Can Wait (Tier 3 - Suppress)
============================================
#   Time                Level  Device IP    Location  Alert Name              Score  Action
12  2024-01-14 22:00    INFO  192.168.3.30  Admin Bldg Printer Out of Paper      2.5   Handle after business hours
```

## Configuration File Reference

### field_mapping.yaml

Defines field alignment for different monitoring systems:

- Zabbix API format
- Prometheus Alertmanager format
- CSV format
- Plain syslog format

### priority_config.yaml

Defines the priority matrix:

- **Device Criticality Weight (40%)**: Servers 10pts, Network Devices 8pts, Storage 7pts...
- **Department Association Weight (30%)**: OR/ICU/Emergency 10pts, Resuscitation Room 8pts...
- **Time Window Weight (20%)**: Night shift (22:00-06:00) 10pts, Holidays 10pts...
- **Alert Level Weight (10%)**: Critical 10pts, Warning 6pts, Info 3pts

Output thresholds: >=7 Must Handle Immediately, 4-7 Observe, <4 Can Wait

### state_machine.yaml

BPMN-style state machine definition:

- **States**: NEW / ACKNOWLEDGED / ESCALATED / SUPPRESSED / RESOLVED
- **Events**: FIRST_OCCURRENCE / ACK / TIMEOUT_NO_ACK / SUPPRESS_BY_RULE / RESOLVE
- **Timeout Rollback**: NEW state auto-escalates to ESCALATED if not acknowledged within 30 minutes
- **Suppression Rules**: Duplicate alerts (same device_ip + alert_name) within 5 minutes are auto-marked SUPPRESSED

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
