package config

import "flag"

// CmdFlags：cmd/* 进程通用参数（可选）
type CmdFlags struct {
	ConfigPath string
}

func ParseFlags(defaultPath string) CmdFlags {
	var f CmdFlags
	flag.StringVar(&f.ConfigPath, "config", defaultPath, "config yaml path")
	flag.Parse()
	return f
}
