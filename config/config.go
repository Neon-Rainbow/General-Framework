package config

import (
	"flag"
	"fmt"
	"net"
	"strings"
	"sync/atomic"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

var conf atomic.Pointer[Config]

// Config 应用全局配置
type Config struct {
	Server Server `mapstructure:"server"`
	Log    Log    `mapstructure:"log"`
}

// Server HTTP 服务配置
type Server struct {
	Host            string `mapstructure:"host"`
	Port            string `mapstructure:"port"`
	Mode            string `mapstructure:"mode"`
	Version         string `mapstructure:"version"`
	ReadTimeout     int    `mapstructure:"read_timeout"`
	WriteTimeout    int    `mapstructure:"write_timeout"`
	ShutdownTimeout int    `mapstructure:"shutdown_timeout"`
}

// Addr 返回监听地址（兼容 IPv4 / IPv6）
func (s Server) Addr() string {
	return net.JoinHostPort(s.Host, s.Port)
}

func (s Server) ReadTimeoutDuration() time.Duration {
	return time.Duration(s.ReadTimeout) * time.Second
}

func (s Server) WriteTimeoutDuration() time.Duration {
	return time.Duration(s.WriteTimeout) * time.Second
}

func (s Server) ShutdownTimeoutDuration() time.Duration {
	return time.Duration(s.ShutdownTimeout) * time.Second
}

// Log 日志配置
type Log struct {
	FilePath     string `mapstructure:"file_path"`
	Level        string `mapstructure:"level"`
	MaxBodyBytes int    `mapstructure:"max_body_bytes"`
}

func defaultConfig() Config {
	return Config{
		Server: Server{
			Host:            "localhost",
			Port:            "8080",
			Mode:            "debug",
			Version:         "v1",
			ReadTimeout:     10,
			WriteTimeout:    15,
			ShutdownTimeout: 10,
		},
		Log: Log{
			FilePath:     "./output/log.log",
			Level:        "info",
			MaxBodyBytes: 4096,
		},
	}
}

func (c *Config) validate() error {
	if strings.TrimSpace(c.Server.Port) == "" {
		return fmt.Errorf("server.port 不能为空")
	}
	switch c.Server.Mode {
	case "debug", "release", "test":
	default:
		return fmt.Errorf("server.mode 非法: %q (仅支持 debug/release/test)", c.Server.Mode)
	}
	if c.Server.ReadTimeout <= 0 || c.Server.WriteTimeout <= 0 || c.Server.ShutdownTimeout <= 0 {
		return fmt.Errorf("server 超时配置必须大于 0")
	}
	if c.Log.MaxBodyBytes < 0 {
		return fmt.Errorf("log.max_body_bytes 不能小于 0")
	}
	return nil
}

// MustInit 通过命令行参数初始化配置文件并开启热更新监听，失败时 panic
func MustInit() {
	configFilePath := flag.String("config", "etc/config.toml", "配置文件路径")
	flag.Parse()

	if err := Init(*configFilePath, true); err != nil {
		panic(err)
	}
}

// Init 从指定路径加载配置，可选开启文件变更热更新
func Init(configFilePath string, watch bool) error {
	v := viper.New()
	v.SetConfigFile(configFilePath)

	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	cfg := defaultConfig()
	if err := v.Unmarshal(&cfg); err != nil {
		return fmt.Errorf("配置文件解码失败: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return fmt.Errorf("配置校验失败: %w", err)
	}

	conf.Store(&cfg)

	if watch {
		v.OnConfigChange(func(in fsnotify.Event) {
			next := defaultConfig()
			if err := v.Unmarshal(&next); err != nil {
				zap.L().Error("配置热更新解码失败，保留旧配置", zap.String("file", in.Name), zap.Error(err))
				return
			}
			if err := next.validate(); err != nil {
				zap.L().Error("配置热更新校验失败，保留旧配置", zap.String("file", in.Name), zap.Error(err))
				return
			}
			conf.Store(&next)
			zap.L().Info("配置文件已热更新", zap.String("file", in.Name))
		})
		v.WatchConfig()
	}

	return nil
}

// Get 获取当前只读配置快照（并发安全）
func Get() *Config {
	cfg := conf.Load()
	if cfg == nil {
		panic("配置文件未初始化")
	}
	return cfg
}
