package inits

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"sync"
	"zgw/ks/chat_room/user/configs"
	"zgw/ks/chat_room/user/model"
)

var (
	once sync.Once
	err  error
)

func MysqlInit() {
	CM := configs.Conf.Mysql
	// 参考 https://github.com/go-sql-driver/mysql#dsn-data-source-name 获取详情
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		CM.User,
		CM.Password,
		CM.Host,
		CM.Port,
		CM.Database)
	once.Do(func() {
		configs.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	})
	if err != nil {
		panic(err)
		return
	}
	fmt.Println("数据库连接成功")

	if err = configs.DB.AutoMigrate(&model.User{},
		&model.Course{},
		&model.Appointment{}); err != nil {
		panic(err)
		return
	}
	fmt.Println("数据库迁移成功")
}
