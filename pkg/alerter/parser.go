package alerter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Parser 多格式解析器
type Parser struct {
	fieldMapping *FieldMappingConfig
}

// NewParser 创建解析器
func NewParser(fieldMapping *FieldMappingConfig) *Parser {
	return &Parser{fieldMapping: fieldMapping}
}

// ParseAlerts 解析告警数据
func (p *Parser) ParseAlerts(data []byte, format string) ([]Alert, error) {
	if format == "auto" {
		format = detectFormat(data)
	}

	switch format {
	case "json":
		return p.ParseJSON(data)
	case "csv":
		return p.ParseCSV(data)
	case "syslog":
		return p.ParseSyslog(data)
	default:
		return nil, fmt.Errorf("不支持的格式: %s", format)
	}
}

// detectFormat 自动检测格式
func detectFormat(data []byte) string {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{") {
		return "json"
	}
	if strings.Contains(trimmed, ",") && strings.Contains(trimmed, "\n") {
		return "csv"
	}
	return "syslog"
}

// ParseJSON 解析 JSON 格式（Zabbix API / Prometheus Alertmanager）
func (p *Parser) ParseJSON(data []byte) ([]Alert, error) {
	// 尝试解析为 Zabbix API 格式
	var zabbixResult map[string]interface{}
	if err := json.Unmarshal(data, &zabbixResult); err == nil {
		if output, ok := zabbixResult["output"].(map[string]interface{}); ok {
			return p.parseZabbixOutput(output)
		}
		// 检查是否有 "alerts" 包装
		if alertsObj, ok := zabbixResult["alerts"].([]interface{}); ok {
			alerts := make([]Alert, 0, len(alertsObj))
			for _, v := range alertsObj {
				if item, ok := v.(map[string]interface{}); ok {
					// 使用空mapping，让adaptField直接访问标准字段名
					alert := p.adaptField(item, make(map[string]string))
					alerts = append(alerts, alert)
				}
			}
			return alerts, nil
		}
	}

	// 尝试解析为 Prometheus Alertmanager 格式
	var prometheusAlerts []map[string]interface{}
	if err := json.Unmarshal(data, &prometheusAlerts); err == nil {
		return p.parsePrometheusAlerts(prometheusAlerts)
	}

	// 尝试解析为普通 JSON 数组
	var alerts []Alert
	if err := json.Unmarshal(data, &alerts); err == nil {
		return alerts, nil
	}

	// 尝试解析为单一告警对象
	var alert Alert
	if err := json.Unmarshal(data, &alert); err == nil {
		return []Alert{alert}, nil
	}

	return nil, fmt.Errorf("无法解析 JSON 格式")
}

// parseZabbixOutput 解析 Zabbix API output
func (p *Parser) parseZabbixOutput(output map[string]interface{}) ([]Alert, error) {
	alerts := make([]Alert, 0, len(output))
	for _, v := range output {
		if item, ok := v.(map[string]interface{}); ok {
			alert := p.adaptField(item, p.fieldMapping.ZabbixAPI)
			alerts = append(alerts, alert)
		}
	}
	return alerts, nil
}

// parsePrometheusAlerts 解析 Prometheus Alertmanager 格式
func (p *Parser) parsePrometheusAlerts(items []map[string]interface{}) ([]Alert, error) {
	alerts := make([]Alert, 0, len(items))
	for _, item := range items {
		alert := p.adaptField(item, p.fieldMapping.Prometheus)
		alerts = append(alerts, alert)
	}
	return alerts, nil
}

// ParseCSV 解析 CSV 格式
func (p *Parser) ParseCSV(data []byte) ([]Alert, error) {
	reader := csv.NewReader(strings.NewReader(string(data)))

	// 读取表头
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("读取 CSV 表头失败: %w", err)
	}

	// 构建字段索引映射
	fieldIndex := make(map[string]int)
	for i, h := range headers {
		fieldIndex[strings.ToLower(strings.TrimSpace(h))] = i
	}

	var alerts []Alert
	lineNum := 1
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		lineNum++
		if err != nil {
			continue
		}

		item := make(map[string]interface{})
		for _, mapping := range p.fieldMapping.CSV {
			if idx, ok := fieldIndex[strings.ToLower(mapping)]; ok && idx < len(record) {
				item[mapping] = strings.TrimSpace(record[idx])
			}
		}

		alert := p.adaptField(item, p.fieldMapping.CSV)
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// ParseSyslog 解析 syslog 格式
func (p *Parser) ParseSyslog(data []byte) ([]Alert, error) {
	lines := strings.Split(string(data), "\n")
	alerts := make([]Alert, 0)

	// syslog 正则：timestamp + severity + message
	syslogRegex := regexp.MustCompile(`^(\w{3}\s+\d+\s+\d+:\d+:\d+)\s+(\w+)\s+(.*)$`)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := syslogRegex.FindStringSubmatch(line)
		if len(matches) >= 4 {
			timestampStr := matches[1]
			severity := matches[2]
			message := matches[3]

			timestamp, err := time.Parse("Jan 02 15:04:05", timestampStr)
			if err != nil {
				timestamp = time.Now()
			}

			alert := Alert{
				Timestamp:   timestamp,
				Severity:    p.normalizeSeverity(severity),
				Description: message,
			}

			// 从消息中提取设备IP和告警名
			ipRegex := regexp.MustCompile(`\b(\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3})\b`)
			ipMatches := ipRegex.FindStringSubmatch(message)
			if len(ipMatches) >= 2 {
				alert.DeviceIP = ipMatches[1]
			}

			alerts = append(alerts, alert)
		}
	}

	return alerts, nil
}

// adaptField 将不同格式字段映射为统一 Alert 结构
func (p *Parser) adaptField(item map[string]interface{}, mapping map[string]string) Alert {
	alert := Alert{}

	// 首先尝试用mapping映射
	for targetField, sourceField := range mapping {
		if val, ok := item[sourceField]; ok {
			p.setAlertField(&alert, targetField, val)
		}
	}

	// 如果mapping没有匹配到，尝试直接使用目标字段名（适用于已标准化的数据）
	if alert.Timestamp.IsZero() {
		if val, ok := item["timestamp"]; ok {
			p.setAlertField(&alert, "timestamp", val)
		}
	}
	if alert.Severity == "" {
		if val, ok := item["severity"]; ok {
			p.setAlertField(&alert, "severity", val)
		}
	}
	if alert.DeviceIP == "" {
		if val, ok := item["device_ip"]; ok {
			p.setAlertField(&alert, "device_ip", val)
		}
	}
	if alert.DeviceType == "" {
		if val, ok := item["device_type"]; ok {
			p.setAlertField(&alert, "device_type", val)
		}
	}
	if alert.DeviceLocation == "" {
		if val, ok := item["device_location"]; ok {
			p.setAlertField(&alert, "device_location", val)
		}
	}
	if alert.AlertName == "" {
		if val, ok := item["alert_name"]; ok {
			p.setAlertField(&alert, "alert_name", val)
		}
	}
	if alert.Description == "" {
		if val, ok := item["description"]; ok {
			p.setAlertField(&alert, "description", val)
		}
	}

	// 应用默认值
	if alert.State == "" {
		alert.State = "ALARM_NEW"
	}

	// 解析 first_occurrence
	if fo, ok := item["first_occurrence"].(string); ok {
		if t, err := time.Parse(time.RFC3339, fo); err == nil {
			alert.FirstOccurrence = t
		}
	} else if fo, ok := item["first_occurrence"].(float64); ok {
		alert.FirstOccurrence = time.Unix(int64(fo), 0)
	}

	// 解析 acknowledged
	if ack, ok := item["acknowledged"].(bool); ok {
		alert.Acknowledged = ack
	} else if ackStr, ok := item["acknowledged"].(string); ok {
		alert.Acknowledged = ackStr == "true" || ackStr == "yes"
	}

	// 解析 resolved
	if res, ok := item["resolved"].(bool); ok {
		alert.Resolved = res
	} else if resStr, ok := item["resolved"].(string); ok {
		alert.Resolved = resStr == "true" || resStr == "yes"
	}

	// 解析 acknowledged_by
	if ackBy, ok := item["acked_by"].(string); ok {
		alert.AcknowledgedBy = ackBy
	}

	// 解析 id
	if id, ok := item["id"].(string); ok {
		alert.ID = id
	}

	return alert
}

// setAlertField 设置告警字段
func (p *Parser) setAlertField(alert *Alert, field string, val interface{}) {
	switch field {
	case "timestamp":
		if strVal, ok := val.(string); ok {
			if t, err := time.Parse(time.RFC3339, strVal); err == nil {
				alert.Timestamp = t
			}
		} else if floatVal, ok := val.(float64); ok {
			alert.Timestamp = time.Unix(int64(floatVal), 0)
		}
	case "severity":
		if strVal, ok := val.(string); ok {
			alert.Severity = p.normalizeSeverity(strVal)
		}
	case "device_ip":
		if strVal, ok := val.(string); ok {
			alert.DeviceIP = strVal
		}
	case "device_type":
		if strVal, ok := val.(string); ok {
			alert.DeviceType = strVal
		}
	case "device_location":
		if strVal, ok := val.(string); ok {
			alert.DeviceLocation = strVal
		}
	case "alert_name":
		if strVal, ok := val.(string); ok {
			alert.AlertName = strVal
		}
	case "description":
		if strVal, ok := val.(string); ok {
			alert.Description = strVal
		}
	}
}

// normalizeSeverity 标准化告警级别
func (p *Parser) normalizeSeverity(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case s == "critical" || s == "crit" || s == "1" || s == "emerg" || s == "emergency":
		return "Critical"
	case s == "warning" || s == "warn" || s == "2" || s == "err" || s == "error":
		return "Warning"
	case s == "info" || s == "information" || s == "3" || s == "notice" || s == "debug":
		return "Info"
	default:
		return "Warning"
	}
}

// LoadFieldMapping 从 YAML 文件加载字段映射配置
func LoadFieldMapping(path string) (*FieldMappingConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config FieldMappingConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// ParseTimestamp 解析时间戳
func ParseTimestamp(val interface{}) time.Time {
	switch v := val.(type) {
	case string:
		formats := []string{
			time.RFC3339,
			"2006-01-02 15:04:05",
			"2006-01-02T15:04:05",
			"Jan 02 15:04:05",
		}
		for _, format := range formats {
			if t, err := time.Parse(format, v); err == nil {
				return t
			}
		}
	case float64:
		return time.Unix(int64(v), 0)
	case int64:
		return time.Unix(v, 0)
	}
	return time.Now()
}

// ConvertToFloat 转换值为 float64
func ConvertToFloat(val interface{}) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return 0
}