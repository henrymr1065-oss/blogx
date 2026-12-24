package core

import (
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
)

// 读取配置文件
var confPath = "settings.yaml"

type System struct {
	Ip   string `yaml:"ip"`
	Port int    `yaml:"port"`
}
type Config struct {
	System System `yaml:"system"`
}

// test push
func ReadConf() {
	byteData, err := os.ReadFile(confPath)
	if err != nil {
		panic(err)
	}
	var config Config
	err = yaml.Unmarshal(byteData, &config)
	if err != nil {
		panic(fmt.Sprintf("yaml配置文件格式错误: %s", err))
	}
	fmt.Println(config)

}
