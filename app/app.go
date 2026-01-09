package app

import (
	"log"

	"github.com/spf13/viper"
)

// โครงสร้าง Config ที่ map กับไฟล์ YAML
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Firebase FirebaseConfig `mapstructure:"firebase"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
}

type FirebaseConfig struct {
	ProjectID string `mapstructure:"project_id"`
}

// ฟังก์ชันสำหรับโหลด Config
func LoadConfig() *Config {
	viper.AddConfigPath("./config") // โฟลเดอร์ที่เก็บไฟล์
	viper.SetConfigName("config")   // ชื่อไฟล์ (ไม่ต้องใส่นามสกุล)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %s", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("Unable to decode into struct: %v", err)
	}

	return &config
}