package alerter

import (
	"time"
)

// Alert 统一告警结构
type Alert struct {
	ID                string    `json:"id"`
	Timestamp         time.Time `json:"timestamp"`
	Severity          string    `json:"severity"` // Critical/Warning/Info
	DeviceIP          string    `json:"device_ip"`
	DeviceType        string    `json:"device_type"`
	DeviceLocation    string    `json:"device_location"`
	AlertName         string    `json:"alert_name"`
	Description       string    `json:"description"`
	FirstOccurrence   time.Time `json:"first_occurrence"`
	Acknowledged      bool      `json:"acknowledged"`
	AcknowledgedBy    string    `json:"acknowledged_by"`
	Resolved          bool      `json:"resolved"`
	State             string    `json:"state"` // ALARM_NEW/ACKNOWLEDGED/ESCALATED/SUPPRESSED/RESOLVED
}

// FieldMappingConfig 字段映射配置
type FieldMappingConfig struct {
	ZabbixAPI    map[string]string `yaml:"zabbix_api"`
	Prometheus   map[string]string `yaml:"prometheus"`
	CSV          map[string]string `yaml:"csv"`
	Syslog       map[string]string `yaml:"syslog"`
	Defaults     map[string]interface{} `yaml:"defaults"`
	RequiredFields []string        `yaml:"required_fields"`
}