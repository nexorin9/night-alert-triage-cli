package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"night-alert-triage-cli/pkg/alerter"
	"night-alert-triage-cli/pkg/priority"
	"night-alert-triage-cli/pkg/statemachine"
)

// LoadFieldMapping 加载字段映射配置
func LoadFieldMapping(path string) (*alerter.FieldMappingConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取字段映射配置文件失败: %w", err)
	}

	var config alerter.FieldMappingConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析字段映射配置失败: %w", err)
	}

	// 验证必填字段
	if len(config.ZabbixAPI) == 0 {
		return nil, fmt.Errorf("字段映射配置缺失: ZabbixAPI")
	}

	return &config, nil
}

// LoadPriorityConfig 加载优先级配置
func LoadPriorityConfig(path string) (*priority.PriorityConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取优先级配置文件失败: %w", err)
	}

	var config priority.PriorityConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析优先级配置失败: %w", err)
	}

	// 验证权重总和（允许浮点误差 ±0.001）
	totalWeight := config.Weights.DeviceKey + config.Weights.LocationKey +
		config.Weights.TimeWindowKey + config.Weights.SeverityKey
	if totalWeight < 0.999 || totalWeight > 1.001 {
		return nil, fmt.Errorf("权重总和不等于1.0: %f", totalWeight)
	}

	return &config, nil
}

// LoadStateMachine 加载状态机配置
func LoadStateMachine(path string) (*statemachine.StateMachineConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取状态机配置文件失败: %w", err)
	}

	var config statemachine.StateMachineConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析状态机配置失败: %w", err)
	}

	// 验证状态定义
	if len(config.States) == 0 {
		return nil, fmt.Errorf("状态机配置缺失: 状态定义")
	}

	return &config, nil
}

// ValidateConfig 校验配置
func ValidateConfig(fieldMappingPath, priorityConfigPath, stateMachinePath string) error {
	// 校验字段映射配置
	_, err := LoadFieldMapping(fieldMappingPath)
	if err != nil {
		return fmt.Errorf("字段映射配置校验失败: %w", err)
	}

	// 校验优先级配置
	_, err = LoadPriorityConfig(priorityConfigPath)
	if err != nil {
		return fmt.Errorf("优先级配置校验失败: %w", err)
	}

	// 校验状态机配置
	_, err = LoadStateMachine(stateMachinePath)
	if err != nil {
		return fmt.Errorf("状态机配置校验失败: %w", err)
	}

	return nil
}

// ResolveConfigPath 解析配置路径（支持相对路径/绝对路径）
func ResolveConfigPath(baseDir, fileName string) string {
	if filepath.IsAbs(fileName) {
		return fileName
	}
	return filepath.Join(baseDir, fileName)
}

// WatchConfigFile 监听配置文件变更
func WatchConfigFile(path string, callback func()) error {
	// 简化实现：不做实际的文件监听
	// 实际实现需要使用 fsnotify 或类似库
	_ = callback
	return nil
}