package statemachine

import (
	"fmt"
	"time"

	"night-alert-triage-cli/pkg/alerter"
)

// StateMachineConfig 状态机配置
type StateMachineConfig struct {
	States       []StateConfig     `yaml:"states"`
	Events       []EventConfig     `yaml:"events"`
	Transitions  []TransitionConfig `yaml:"transitions"`
	TimeoutRules []TimeoutRule     `yaml:"timeout_rules"`
	SuppressionRules []SuppressionRule `yaml:"suppression_rules"`
}

// StateConfig 状态配置
type StateConfig struct {
	Name  string `yaml:"name"`
	Color string `yaml:"color"`
}

// EventConfig 事件配置
type EventConfig struct {
	Name string `yaml:"name"`
}

// TransitionConfig 流转配置
type TransitionConfig struct {
	FromState string `yaml:"from_state"`
	Event     string `yaml:"event"`
	ToState   string `yaml:"to_state"`
}

// TimeoutRule 超时规则
type TimeoutRule struct {
	State      string `yaml:"state"`
	TimeoutMin int    `yaml:"timeout_min"`
	TargetState string `yaml:"target_state"`
}

// SuppressionRule 抑制规则
type SuppressionRule struct {
	MatchFields []string `yaml:"match_fields"`
	WindowMin  int      `yaml:"window_min"`
	TargetState string `yaml:"target_state"`
}

// StateMachine 状态机
type StateMachine struct {
	config         *StateMachineConfig
	transitionMap  map[string]map[string]string // fromState+event -> toState
	timeoutTracker map[string]time.Time        // alertID -> last transition time
}

// NewStateMachine 创建状态机
func NewStateMachine(config *StateMachineConfig) *StateMachine {
	sm := &StateMachine{
		config:         config,
		transitionMap:  make(map[string]map[string]string),
		timeoutTracker: make(map[string]time.Time),
	}

	// 构建流转映射
	for _, t := range config.Transitions {
		if sm.transitionMap[t.FromState] == nil {
			sm.transitionMap[t.FromState] = make(map[string]string)
		}
		sm.transitionMap[t.FromState][t.Event] = t.ToState
	}

	return sm
}

// Process 处理告警状态
func (sm *StateMachine) Process(alert *alerter.Alert) *alerter.Alert {
	// 如果已解决，直接返回
	if alert.Resolved {
		alert.State = "ALARM_RESOLVED"
		return alert
	}

	// 如果已确认但未解决，检查是否需要升级
	if alert.Acknowledged && alert.State == "ALARM_NEW" {
		alert.State = "ALARM_ACKNOWLEDGED"
	}

	// 检查超时升级
	sm.checkTimeout(alert)

	// 应用抑制规则
	sm.applySuppression(alert)

	return alert
}

// CanTransition 判断是否可流转
func (sm *StateMachine) CanTransition(currentState, event string) bool {
	if sm.transitionMap[currentState] == nil {
		return false
	}
	_, ok := sm.transitionMap[currentState][event]
	return ok
}

// Transition 执行流转
func (sm *StateMachine) Transition(alert *alerter.Alert, event string) string {
	if !sm.CanTransition(alert.State, event) {
		return alert.State
	}

	newState := sm.transitionMap[alert.State][event]
	alert.State = newState
	sm.timeoutTracker[alert.ID] = time.Now()
	return newState
}

// checkTimeout 检查超时回滚
func (sm *StateMachine) checkTimeout(alert *alerter.Alert) {
	for _, rule := range sm.config.TimeoutRules {
		if alert.State == rule.State {
			// 获取上次状态转换时间
			lastTime := sm.timeoutTracker[alert.ID]
			if lastTime.IsZero() {
				lastTime = alert.Timestamp
			}

			elapsed := time.Since(lastTime)
			if elapsed.Minutes() >= float64(rule.TimeoutMin) {
				alert.State = rule.TargetState
				sm.timeoutTracker[alert.ID] = time.Now()
			}
		}
	}
}

// applySuppression 应用抑制规则
func (sm *StateMachine) applySuppression(alert *alerter.Alert) {
	// 简化版：已确认的告警标记为 SUPPRESSED
	if alert.Acknowledged && alert.State == "ALARM_NEW" {
		alert.State = "ALARM_SUPPRESSED"
	}
}

// GetStateColor 获取状态颜色
func (sm *StateMachine) GetStateColor(state string) string {
	for _, s := range sm.config.States {
		if s.Name == state {
			return s.Color
		}
	}
	return "white"
}

// LoadStateMachine 从配置加载状态机
func LoadStateMachine(config *StateMachineConfig) *StateMachine {
	return NewStateMachine(config)
}

// StateMachineToString 状态机转为字符串描述
func (sm *StateMachine) StateMachineToString() string {
	result := "状态机定义:\n"
	for _, s := range sm.config.States {
		result += fmt.Sprintf("  状态: %s (颜色: %s)\n", s.Name, s.Color)
	}
	result += "\n流转规则:\n"
	for _, t := range sm.config.Transitions {
		result += fmt.Sprintf("  %s + %s -> %s\n", t.FromState, t.Event, t.ToState)
	}
	return result
}