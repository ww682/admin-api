package entity

import "admin-api/common/util"

// SysOperationLog 系统操作日志实体（对应数据库表sys_operation_log）
type SysOperationLog struct {
	ID         uint       `gorm:"column:id;comment:'主键';primaryKey;NOT NULL" json:"id"`                    // 主键ID
	AdminId    uint       `gorm:"column:admin_id;comment:'管理员ID';NOT NULL" json:"adminId"`                // 操作人管理员ID
	Username   string     `gorm:"column:username;varchar(64);comment:'管理员账号';NOT NULL" json:"username"` // 操作人账号
	Method     string     `gorm:"column:method;varchar(64);comment:'请求方式';NOT NULL" json:"method"`       // HTTP请求方式（GET/POST/PUT等）
	Ip         string     `gorm:"column:ip;varchar(64);comment:'操作IP地址'" json:"ip"`                      // 操作时的IP地址
	Url        string     `gorm:"column:url;varchar(500);comment:'请求URL'" json:"url"`                      // 操作的接口URL路径
	CreateTime util.HTime `gorm:"column:create_time;comment:'操作时间'" json:"createTime"`          // 操作发生的时间
}

// TableName 指定结构体对应的数据库表名
func (SysOperationLog) TableName() string {
	return "sys_operation_log"
}

// SysOperationLogIdDto 单个删除操作日志的参数DTO（数据传输对象）
type SysOperationLogIdDto struct {
	Id uint `json:"id"` // 要删除的操作日志ID
}

// BatchDeleteSysOperationLogDto 批量删除操作日志的参数DTO
type BatchDeleteSysOperationLogDto struct {
	Ids []uint `json:"ids"` // 要删除的操作日志ID列表
}
