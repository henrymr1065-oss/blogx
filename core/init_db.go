package core

import (
	"blogx_server/global"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

func InitDB() *gorm.DB {
	// 连接数据库
	dc := global.Config.DB   // 读库
	dc1 := global.Config.DB1 // 写库
	// TODO: pgsql的支持
	db, err := gorm.Open(mysql.Open(dc.DSN()), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true, // 不生成外键约束
	})
	if err != nil {
		logrus.Fatalf("数据库连接失败 %s", err)
	}
	fmt.Println(db, err)
	sqlDB, err := db.DB()

	// SetMaxIdleConns 设置空闲连接池中的最大连接数。
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns 设置数据库的最大打开连接数。
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime 设置连接可以重复使用的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)
	logrus.Infof("数据库连接成功")
	if !dc1.Empty() {
		// 读写库不为空就注册读写分离的配置
		err := db.Use(dbresolver.Register(dbresolver.Config{
			Sources:  []gorm.Dialector{mysql.Open(dc1.DSN())}, // 写的
			Replicas: []gorm.Dialector{mysql.Open(dc.DSN())},  // 读的
			Policy:   dbresolver.RandomPolicy{},
			// ResolverModeReplica: true,
		}))
		if err != nil {
			logrus.Fatal("读写配置错误 %s", err)
		}
	}

	// .Register(dbresolver.Config{
	// 	// use `db1` as sources (DB's default connection), `db5` as replicas for `User`, `Address`
	// 	Replicas: []gorm.Dialector{mysql.Open("db5_dsn")},
	// }, &User{}, &Address{}).Register(dbresolver.Config{
	// 	// use `db6`, `db7` as sources, `db8` as replicas for `orders`, `Product`
	// 	Sources:  []gorm.Dialector{mysql.Open("db6_dsn"), mysql.Open("db7_dsn")},
	// 	Replicas: []gorm.Dialector{mysql.Open("db8_dsn")},
	// }, "orders", &Product{}, "secondary"))
	return db
}
