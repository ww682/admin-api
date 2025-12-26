package db

import (
	"admin-api/api/entity"
	"admin-api/common/config"
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"time"
)

var Db *gorm.DB

func SetupDBLink() {
	var err error
	dsn := config.Config.Db.Username + ":" + config.Config.Db.Password + "@tcp(" + config.Config.Db.Host + ":" + config.Config.Db.Port + ")/" + config.Config.Db.Db + "?charset=" + config.Config.Db.Charset + "&parseTime=True&loc=Local"
	Db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("数据库连接失败")
	}

	// 使用AutoMigrate自动创建表结构
	err = Db.AutoMigrate(
		&entity.SysAdmin{},
		&entity.SysMenu{},
		&entity.SysLoginInfo{},
		&entity.SysOperationLog{},
		&entity.SysDept{},
		&entity.SysPost{},
		&entity.SysRole{},
		&entity.SysRoleMenu{},
	)
	if err != nil {
		fmt.Println("自动迁移失败:", err)
	}

	sqlDB, err := Db.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	if err != nil {
		fmt.Println("数据库连接错误")
	}
}
