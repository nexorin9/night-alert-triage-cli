package priority

import (
	"sort"

	"night-alert-triage-cli/pkg/alerter"
)

// PriorityConfig 优先级配置
type PriorityConfig struct {
	Weights       WeightsConfig       `yaml:"weights"`
	DeviceScores  map[string]int      `yaml:"device_scores"`
	LocationScores map[string]int    `yaml:"location_scores"`
	TimeScores    map[string]int      `yaml:"time_scores"`
	SeverityScores map[string]int    `yaml:"severity_scores"`
	Tiers         TiersConfig         `yaml:"tiers"`
	SpecialRules  SpecialRulesConfig  `yaml:"special_rules"`
}

// WeightsConfig 权重配置
type WeightsConfig struct {
	DeviceKey     float64 `yaml:"device_key"`
	LocationKey   float64 `yaml:"location_key"`
	TimeWindowKey float64 `yaml:"time_window_key"`
	SeverityKey   float64 `yaml:"severity_key"`
}

// TiersConfig 三级输出阈值
type TiersConfig struct {
	UrgentMinScore  float64 `yaml:"urgent_min_score"`  // >=7 须立刻
	WatchMinScore   float64 `yaml:"watch_min_score"`   // >=4 观察
	// <4 可暂缓
}

// SpecialRulesConfig 特殊规则
type SpecialRulesConfig struct {
	DeduplicateSameDeviceAlert bool `yaml:"deduplicate_same_device_alert"`
	Acknowledged降权           bool `yaml:"acknowledged_deweight"`
	Resolved排除              bool `yaml:"resolved_exclude"`
}

// PriorityQueue 优先级队列
type PriorityQueue struct {
	config       *PriorityConfig
	tier1Urgent  []*alerter.Alert // 须立刻
	tier2Watch   []*alerter.Alert // 观察
	tier3Suppress []*alerter.Alert // 可暂缓
}

// NewPriorityQueue 创建优先级队列
func NewPriorityQueue(config *PriorityConfig) *PriorityQueue {
	return &PriorityQueue{
		config:       config,
		tier1Urgent:  make([]*alerter.Alert, 0),
		tier2Watch:   make([]*alerter.Alert, 0),
		tier3Suppress: make([]*alerter.Alert, 0),
	}
}

// AddAlerts 添加告警到队列
func (pq *PriorityQueue) AddAlerts(alerts []alerter.Alert) {
	for i := range alerts {
		alert := &alerts[i]
		tier := pq.ClassifyTier(alert)
		switch tier {
		case "urgent":
			pq.tier1Urgent = append(pq.tier1Urgent, alert)
		case "watch":
			pq.tier2Watch = append(pq.tier2Watch, alert)
		case "suppress":
			pq.tier3Suppress = append(pq.tier3Suppress, alert)
		}
	}
}

// CalculateScore 计算单条告警综合分数
func (pq *PriorityQueue) CalculateScore(alert *alerter.Alert) float64 {
	deviceScore := pq.getDeviceScore(alert)
	locationScore := pq.getLocationScore(alert)
	timeScore := pq.getTimeScore(alert)
	severityScore := pq.getSeverityScore(alert)

	total := float64(deviceScore)*pq.config.Weights.DeviceKey +
		float64(locationScore)*pq.config.Weights.LocationKey +
		float64(timeScore)*pq.config.Weights.TimeWindowKey +
		float64(severityScore)*pq.config.Weights.SeverityKey

	return total
}

// getDeviceScore 获取设备关键性分数
func (pq *PriorityQueue) getDeviceScore(alert *alerter.Alert) int {
	score, ok := pq.config.DeviceScores[alert.DeviceType]
	if !ok {
		return 5 // 默认分数
	}
	return score
}

// getLocationScore 获取科室关联分数
func (pq *PriorityQueue) getLocationScore(alert *alerter.Alert) int {
	score, ok := pq.config.LocationScores[alert.DeviceLocation]
	if !ok {
		return 3 // 默认分数
	}
	return score
}

// getTimeScore 获取时间窗口分数
func (pq *PriorityQueue) getTimeScore(alert *alerter.Alert) int {
	hour := alert.Timestamp.Hour()
	weekday := alert.Timestamp.Weekday()

	// 夜班 22:00-06:00
	if hour >= 22 || hour < 6 {
		return pq.config.TimeScores["night_shift"]
	}
	// 节假日
	if weekday == 0 || weekday == 6 {
		return pq.config.TimeScores["holiday"]
	}
	// 工作日白天
	if hour >= 8 && hour < 18 {
		return pq.config.TimeScores["workday"]
	}
	// 工作日晚间
	return pq.config.TimeScores["workday_evening"]
}

// getSeverityScore 获取告警级别分数
func (pq *PriorityQueue) getSeverityScore(alert *alerter.Alert) int {
	score, ok := pq.config.SeverityScores[alert.Severity]
	if !ok {
		return 5
	}
	return score
}

// SortQueue 按分数降序排序
func (pq *PriorityQueue) SortQueue() {
	// 按分数降序排序
	sort.Slice(pq.tier1Urgent, func(i, j int) bool {
		return pq.CalculateScore(pq.tier1Urgent[i]) > pq.CalculateScore(pq.tier1Urgent[j])
	})
	sort.Slice(pq.tier2Watch, func(i, j int) bool {
		return pq.CalculateScore(pq.tier2Watch[i]) > pq.CalculateScore(pq.tier2Watch[j])
	})
	sort.Slice(pq.tier3Suppress, func(i, j int) bool {
		return pq.CalculateScore(pq.tier3Suppress[i]) > pq.CalculateScore(pq.tier3Suppress[j])
	})
}

// ClassifyTier 分三级
func (pq *PriorityQueue) ClassifyTier(alert *alerter.Alert) string {
	score := pq.CalculateScore(alert)

	if score >= pq.config.Tiers.UrgentMinScore {
		return "urgent"
	}
	if score >= pq.config.Tiers.WatchMinScore {
		return "watch"
	}
	return "suppress"
}

// GetSorted 获取排序后的告警列表
func (pq *PriorityQueue) GetSorted() []*alerter.Alert {
	result := make([]*alerter.Alert, 0)

	// 先添加 urgent
	for _, a := range pq.tier1Urgent {
		result = append(result, a)
	}
	// 再添加 watch
	for _, a := range pq.tier2Watch {
		result = append(result, a)
	}
	// 最后添加 suppress
	for _, a := range pq.tier3Suppress {
		result = append(result, a)
	}

	return result
}

// LoadPriorityConfig 从配置加载优先级配置
func LoadPriorityConfig(config *PriorityConfig) *PriorityQueue {
	return NewPriorityQueue(config)
}