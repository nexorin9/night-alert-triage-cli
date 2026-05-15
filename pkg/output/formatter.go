package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"night-alert-triage-cli/pkg/alerter"
)

// Formatter 输出格式化器
type Formatter struct{}

// NewFormatter 创建格式化器
func NewFormatter() *Formatter {
	return &Formatter{}
}

// FormatConsole 控制台彩色输出
func (f *Formatter) FormatConsole(alerts []*alerter.Alert) {
	if len(alerts) == 0 {
		fmt.Println("无告警")
		return
	}

	// 分三级输出
	urgentPrinted := false
	watchPrinted := false
	suppressPrinted := false

	for _, alert := range alerts {
		score := calculateScoreSimple(alert)
		tier := classfyTierSimple(score)

		switch tier {
		case "urgent":
			if !urgentPrinted {
				fmt.Println("=== 须立刻处理 ===")
				urgentPrinted = true
			}
			f.printAlert(alert, score)
		case "watch":
			if !watchPrinted {
				fmt.Println("=== 观察 ===")
				watchPrinted = true
			}
			f.printAlert(alert, score)
		case "suppress":
			if !suppressPrinted {
				fmt.Println("=== 可暂缓 ===")
				suppressPrinted = true
			}
			f.printAlert(alert, score)
		}
	}
}

// printAlert 打印单条告警
func (f *Formatter) printAlert(alert *alerter.Alert, score float64) {
	color := getSeverityColor(alert.Severity)
	timeStr := alert.Timestamp.Format("01-02 15:04")
	deviceIP := alert.DeviceIP
	if deviceIP == "" {
		deviceIP = "-"
	}
	location := alert.DeviceLocation
	if location == "" {
		location = "-"
	}
	alertName := alert.AlertName
	if alertName == "" {
		alertName = "-"
	}

	suggestion := getSuggestion(score)

	fmt.Printf("[%s] %s %s %s %s %.1f分 %s\n",
		color, timeStr, alert.Severity, deviceIP, location, score, suggestion)
}

// FormatPrintable 打印友好格式
func (f *Formatter) FormatPrintable(alerts []*alerter.Alert) {
	if len(alerts) == 0 {
		fmt.Println("无告警")
		return
	}

	// 页眉
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("                    夜班告警分级清单")
	fmt.Printf("                    生成时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println(strings.Repeat("=", 60))

	// 分三级输出
	f.printTier("须立刻处理", alerts, 7.0, 10.0)
	f.printTier("观察", alerts, 4.0, 7.0)
	f.printTier("可暂缓", alerts, 0.0, 4.0)

	// 页脚
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("共 %d 条告警\n", len(alerts))
}

// printTier 打印分级
func (f *Formatter) printTier(title string, alerts []*alerter.Alert, minScore, maxScore float64) {
	hasContent := false
	for _, alert := range alerts {
		score := calculateScoreSimple(alert)
		if score >= minScore && score < maxScore {
			if !hasContent {
				fmt.Printf("\n【%s】\n", title)
				fmt.Println(strings.Repeat("-", 60))
				hasContent = true
			}
			f.printAlertTruncated(alert, score)
		}
	}
}

// printAlertTruncated 打印告警（截断60字符）
func (f *Formatter) printAlertTruncated(alert *alerter.Alert, score float64) {
	timeStr := alert.Timestamp.Format("01-02 15:04")
	deviceIP := alert.DeviceIP
	if deviceIP == "" {
		deviceIP = "-"
	}
	location := alert.DeviceLocation
	if location == "" {
		location = "-"
	}
	alertName := alert.AlertName
	if alertName == "" {
		alertName = "-"
	}
	description := alert.Description
	if len(description) > 60 {
		description = description[:57] + "..."
	}

	suggestion := getSuggestion(score)

	fmt.Printf("%s|%s|%s|%s|%s|%.1f|%s\n",
		timeStr, alert.Severity, deviceIP, location, alertName, score, suggestion)
}

// FormatFileCSV 导出 CSV 格式
func (f *Formatter) FormatFileCSV(alerts []*alerter.Alert, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入表头
	writer.Write([]string{"时间", "级别", "设备IP", "位置", "告警名", "描述", "分数", "处理建议"})

	// 写入数据
	for _, alert := range alerts {
		score := calculateScoreSimple(alert)
		suggestion := getSuggestion(score)
		writer.Write([]string{
			alert.Timestamp.Format("2006-01-02 15:04:05"),
			alert.Severity,
			alert.DeviceIP,
			alert.DeviceLocation,
			alert.AlertName,
			alert.Description,
			fmt.Sprintf("%.1f", score),
			suggestion,
		})
	}

	return nil
}

// FormatFileJSON 导出 JSON 格式
func (f *Formatter) FormatFileJSON(alerts []*alerter.Alert, path string) error {
	type OutputAlert struct {
		Timestamp   string `json:"timestamp"`
		Severity    string `json:"severity"`
		DeviceIP    string `json:"device_ip"`
		DeviceType  string `json:"device_type"`
		Location    string `json:"device_location"`
		AlertName   string `json:"alert_name"`
		Description string `json:"description"`
		Score       float64 `json:"score"`
		Tier        string `json:"tier"`
		Suggestion  string `json:"suggestion"`
	}

	output := make([]OutputAlert, 0, len(alerts))
	for _, alert := range alerts {
		score := calculateScoreSimple(alert)
		tier := classfyTierSimple(score)
		suggestion := getSuggestion(score)

		output = append(output, OutputAlert{
			Timestamp:   alert.Timestamp.Format(time.RFC3339),
			Severity:    alert.Severity,
			DeviceIP:    alert.DeviceIP,
			DeviceType:  alert.DeviceType,
			Location:    alert.DeviceLocation,
			AlertName:   alert.AlertName,
			Description: alert.Description,
			Score:       score,
			Tier:        tier,
			Suggestion:  suggestion,
		})
	}

	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// FormatFileYAML 导出 YAML 格式
func (f *Formatter) FormatFileYAML(alerts []*alerter.Alert, path string) error {
	type OutputAlert struct {
		Timestamp   string `yaml:"timestamp"`
		Severity    string `yaml:"severity"`
		DeviceIP    string `yaml:"device_ip"`
		DeviceType  string `yaml:"device_type"`
		Location    string `yaml:"device_location"`
		AlertName   string `yaml:"alert_name"`
		Description string `yaml:"description"`
		Score       float64 `yaml:"score"`
		Tier        string `yaml:"tier"`
		Suggestion  string `yaml:"suggestion"`
	}

	output := make([]OutputAlert, 0, len(alerts))
	for _, alert := range alerts {
		score := calculateScoreSimple(alert)
		tier := classfyTierSimple(score)
		suggestion := getSuggestion(score)

		output = append(output, OutputAlert{
			Timestamp:   alert.Timestamp.Format(time.RFC3339),
			Severity:    alert.Severity,
			DeviceIP:    alert.DeviceIP,
			DeviceType:  alert.DeviceType,
			Location:    alert.DeviceLocation,
			AlertName:   alert.AlertName,
			Description: alert.Description,
			Score:       score,
			Tier:        tier,
			Suggestion:  suggestion,
		})
	}

	data, err := yaml.Marshal(output)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// getSeverityColor 获取严重级别颜色
func getSeverityColor(severity string) string {
	switch severity {
	case "Critical":
		return "\033[31mCritical\033[0m" // 红色
	case "Warning":
		return "\033[33mWarning\033[0m" // 黄色
	case "Info":
		return "\033[32mInfo\033[0m" // 绿色
	default:
		return severity
	}
}

// getSuggestion 获取处理建议
func getSuggestion(score float64) string {
	if score >= 7 {
		return "须立刻处理"
	}
	if score >= 4 {
		return "观察"
	}
	return "可暂缓"
}

// calculateScoreSimple 计算分数（简化版）
func calculateScoreSimple(alert *alerter.Alert) float64 {
	// 基础分数
	severityScore := 5.0
	switch alert.Severity {
	case "Critical":
		severityScore = 10.0
	case "Warning":
		severityScore = 6.0
	case "Info":
		severityScore = 3.0
	}

	// 设备关键性
	deviceScore := 5.0
	switch alert.DeviceType {
	case "服务器":
		deviceScore = 10.0
	case "网络设备":
		deviceScore = 8.0
	case "存储":
		deviceScore = 7.0
	case "精密空调":
		deviceScore = 6.0
	case "UPS":
		deviceScore = 5.0
	}

	// 科室关联
	locationScore := 3.0
	switch alert.DeviceLocation {
	case "手术室", "ICU", "急诊":
		locationScore = 10.0
	case "抢救室":
		locationScore = 8.0
	case "检验科", "药房":
		locationScore = 6.0
	case "普通病房":
		locationScore = 4.0
	case "机房":
		locationScore = 3.0
	}

	// 时间窗口
	timeScore := 6.0
	hour := alert.Timestamp.Hour()
	if hour >= 22 || hour < 6 {
		timeScore = 10.0
	}

	// 加权计算
	return deviceScore*0.4 + locationScore*0.3 + timeScore*0.2 + severityScore*0.1
}

// classfyTierSimple 分类分级
func classfyTierSimple(score float64) string {
	if score >= 7 {
		return "urgent"
	}
	if score >= 4 {
		return "watch"
	}
	return "suppress"
}