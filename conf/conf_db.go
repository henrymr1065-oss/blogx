package conf

import "fmt"

type DB struct {
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	DB       string `yaml:"db"`
	Debug    bool   `yaml:"debug"`  // 打印全部的日志
	Source   string `yaml:"source"` // 数据库源
}

func (db *DB) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local", db.User, db.Password, db.Host, db.Port, db.DB)
}

func (db DB) Empty() bool {
	return db.User == "" && db.Password == "" && db.Host == "" && db.Port == "" && db.DB == ""
}
