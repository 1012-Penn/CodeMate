package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/codemate/codemate/internal/config"
	"github.com/codemate/codemate/internal/tui"
)

const version = "0.1.0"

func main() {
	// 配置搜索路径：命令行参数 → .codemate/config.yaml
	cfgPath := ".codemate/config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "配置加载失败: %v\n", err)
		os.Exit(1)
	}

	cwd, _ := os.Getwd()

	m, err := tui.New(cfg.Providers, version, cwd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "初始化失败: %v\n", err)
		os.Exit(1)
	}

	if err := m.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "运行错误: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	// 设置默认配置路径
	home, err := os.UserHomeDir()
	if err == nil {
		_ = filepath.Join(home, ".config", "codemate", "config.yaml")
	}
}
