package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"night-alert-triage-cli/pkg/alerter"
	"night-alert-triage-cli/pkg/config"
	"night-alert-triage-cli/pkg/output"
	"night-alert-triage-cli/pkg/priority"
	"night-alert-triage-cli/pkg/statemachine"
)

func main() {
	// 定义命令行参数
	inputPath := flag.String("input", "", "告警日志路径，支持 stdin")
	format := flag.String("format", "auto", "输入格式：json/csv/syslog/auto")
	outputType := flag.String("output", "console", "输出格式：console/print/csv/json/yaml")
	outputFile := flag.String("output-file", "", "输出文件路径（用于文件导出）")
	configDir := flag.String("config-dir", "./config", "配置文件目录")
	reload := flag.Bool("reload", false, "热加载配置")
	flag.Parse()

	// 使用 reload 参数（防止编译器警告）
	_ = reload

	// 加载配置
	fieldMapping, err := config.LoadFieldMapping(*configDir + "/field_mapping.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载字段映射配置失败: %v\n", err)
		os.Exit(1)
	}

	priorityCfg, err := config.LoadPriorityConfig(*configDir + "/priority_config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载优先级配置失败: %v\n", err)
		os.Exit(1)
	}

	smCfg, err := config.LoadStateMachine(*configDir + "/state_machine.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载状态机配置失败: %v\n", err)
		os.Exit(1)
	}

	// 初始化各模块
	stateMachine := statemachine.NewStateMachine(smCfg)
	priorityQueue := priority.NewPriorityQueue(priorityCfg)
	formatter := output.NewFormatter()
	parser := alerter.NewParser(fieldMapping)

	// 读取告警数据
	alertsData, err := readInput(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取输入失败: %v\n", err)
		os.Exit(1)
	}

	// 解析告警
	parsedAlerts, err := parser.ParseAlerts(alertsData, *format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "解析告警失败: %v\n", err)
		os.Exit(1)
	}

	// 状态机处理
	for i := range parsedAlerts {
		stateMachine.Process(&parsedAlerts[i])
	}

	// 优先级排序
	priorityQueue.AddAlerts(parsedAlerts)
	sortedAlerts := priorityQueue.GetSorted()

	// 输出结果
	switch *outputType {
	case "console":
		formatter.FormatConsole(sortedAlerts)
	case "print":
		formatter.FormatPrintable(sortedAlerts)
	case "csv":
		if *outputFile != "" {
			formatter.FormatFileCSV(sortedAlerts, *outputFile)
			fmt.Printf("已导出 CSV 到 %s\n", *outputFile)
		} else {
			fmt.Fprintf(os.Stderr, "错误: 需要指定 --output-file 参数\n")
			os.Exit(1)
		}
	case "json":
		if *outputFile != "" {
			formatter.FormatFileJSON(sortedAlerts, *outputFile)
			fmt.Printf("已导出 JSON 到 %s\n", *outputFile)
		} else {
			fmt.Fprintf(os.Stderr, "错误: 需要指定 --output-file 参数\n")
			os.Exit(1)
		}
	case "yaml":
		if *outputFile != "" {
			formatter.FormatFileYAML(sortedAlerts, *outputFile)
			fmt.Printf("已导出 YAML 到 %s\n", *outputFile)
		} else {
			fmt.Fprintf(os.Stderr, "错误: 需要指定 --output-file 参数\n")
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "错误: 不支持的输出格式: %s\n", *outputType)
		os.Exit(1)
	}
}

func readInput(path string) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(path)
}