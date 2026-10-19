package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Docker   DockerConfig   `mapstructure:"docker"`
	Logging  LoggingConfig  `mapstructure:"logging"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"` // debug, release, test
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type string `mapstructure:"type"`
	Path string `mapstructure:"path"`
}

// DockerConfig Docker 配置
type DockerConfig struct {
	DefaultHost string `mapstructure:"default_host"`
}

// LoggingConfig 日志配置
type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"` // json, text
}

var cfg *Config

// loadOptions Load 的可选参数集合
//
// loadOptions 收集通过 Option 注入的 App 模式配置；
// 浏览器部署模式（cmd/server）不传任何 option，行为与历史版本完全一致。
type loadOptions struct {
	// baseDataDir 基础数据目录（如 macOS 的 ~/Library/Application Support/Rubick）。
	// 非空时，相对的 database.path 将解析到该目录下。
	baseDataDir string
}

// Option Load 的可选配置项（函数式选项）
type Option func(*loadOptions)

// WithBaseDataDir 注入基础数据目录。
//
// App 入口（cmd/desktop）通过 mygo.App.Path(mygo.PathUserData) 拿到
// macOS 标准数据目录后传入；internal/ 不允许 import mygo，
// 因此这里只接收纯字符串路径。
func WithBaseDataDir(dir string) Option {
	return func(o *loadOptions) {
		o.baseDataDir = dir
	}
}

// Load 加载配置文件
//
// opts 可选：App 模式通过 WithBaseDataDir 注入基础数据目录；
// 不传时为浏览器部署模式，配置解析行为与历史版本完全一致。
func Load(configPath string, opts ...Option) (*Config, error) {
	var o loadOptions
	for _, opt := range opts {
		opt(&o)
	}

	v := viper.New()

	// 设置默认值
	setDefaults(v)

	// 配置文件设置
	v.SetConfigName("config")
	v.SetConfigType("yaml")

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.AddConfigPath("./configs")
		v.AddConfigPath(".")
		v.AddConfigPath("/etc/rubick")
	}

	// 环境变量支持
	v.SetEnvPrefix("RUBICK")
	v.AutomaticEnv()

	// 读取配置文件
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("读取配置文件失败: %w", err)
		}
		// 配置文件不存在时使用默认值
	}

	// 解析配置
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	// 注入了基础数据目录时，重定位相对的落盘路径（App 模式）
	applyBaseDataDir(cfg, o.baseDataDir)

	return cfg, nil
}

// applyBaseDataDir 将相对的落盘路径重定位到基础数据目录下。
//
// 规则：
//   - 未注入 baseDataDir：不做任何处理（浏览器部署模式）；
//   - database.path 为绝对路径：直接生效，不重定位；
//   - database.path 为相对路径（含默认值 ./data/rubick.db）：
//     丢弃目录段，直接落 baseDataDir 根下（如 <baseDataDir>/rubick.db）。
//     ./data 前缀是 Web 部署约定，App 模式下 macOS 标准目录即数据根，
//     不在其下再嵌一层 data/。
func applyBaseDataDir(cfg *Config, baseDataDir string) {
	if baseDataDir == "" {
		return
	}
	if p := cfg.Database.Path; p != "" && !filepath.IsAbs(p) {
		cfg.Database.Path = filepath.Join(baseDataDir, filepath.Base(p))
	}
}

// setDefaults 设置默认配置值
func setDefaults(v *viper.Viper) {
	// 服务器配置
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.mode", "debug")

	// 数据库配置
	v.SetDefault("database.type", "sqlite")
	v.SetDefault("database.path", "./data/rubick.db")

	// Docker 配置
	v.SetDefault("docker.default_host", "local")

	// 日志配置
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "json")
}

// Get 获取当前配置
func Get() *Config {
	if cfg == nil {
		// 尝试加载默认配置
		var err error
		cfg, err = Load("")
		if err != nil {
			fmt.Fprintf(os.Stderr, "加载配置失败: %v，使用默认配置\n", err)
			cfg = &Config{
				Server: ServerConfig{
					Host: "0.0.0.0",
					Port: 8080,
					Mode: "debug",
				},
				Database: DatabaseConfig{
					Type: "sqlite",
					Path: "./data/rubick.db",
				},
				Docker: DockerConfig{
					DefaultHost: "local",
				},
				Logging: LoggingConfig{
					Level:  "info",
					Format: "json",
				},
			}
		}
	}
	return cfg
}

// Addr 返回服务器监听地址
func (c *ServerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
