package config

import (
	"fmt"
	"log"
	"strings"

	"github.com/spf13/viper"
)

// GlobalConfig 全局配置单例，供全量后端组件只读复用
var GlobalConfig *Config

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Minio    MinioConfig    `mapstructure:"minio"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Storage  StorageConfig  `mapstructure:"storage"`
	SonarQube SonarQubeConfig `mapstructure:"sonarqube"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Env  string `mapstructure:"env"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Dbname   string `mapstructure:"dbname"`
	Sslmode  string `mapstructure:"sslmode"`
	Timezone string `mapstructure:"timezone"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type MinioConfig struct {
	Endpoint   string `mapstructure:"endpoint"`
	AccessKey  string `mapstructure:"access_key"`
	SecretKey  string `mapstructure:"secret_key"`
	Secure     bool   `mapstructure:"secure"`
	BucketName string `mapstructure:"bucket_name"`
}

// LoadConfig 初始化 Viper 并加载配置文件
func LoadConfig(configPath string) *Config {
	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	// 开启环境变量自动替换机制 (例如: DATABASE_HOST 对应 database.host)
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("❌ 读取配置文件失败: %v", err)
	}

	var conf Config
	if err := v.Unmarshal(&conf); err != nil {
		log.Fatalf("❌ 解析配置文件失败: %v", err)
	}

	GlobalConfig = &conf
	fmt.Printf("⚙️  配置文件加载成功! [环境: %s]\n", conf.Server.Env)
	return GlobalConfig
}

type JWTConfig struct {
	Secret            string `mapstructure:"secret"`
	RefreshExpireDays int    `mapstructure:"refresh_expire_days"`
	ExpireHours       int    `mapstructure:"expire_hours"`
}

type StorageConfig struct {
	BasePath string `mapstructure:"base_path"`
}


type SonarQubeConfig struct {
	BaseURL   string `mapstructure:"base_url"`
	AuthToken string `mapstructure:"auth_token"`
}
