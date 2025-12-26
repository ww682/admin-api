package dao

import (
	"admin-api/api/entity"
	. "admin-api/pkg/db"
)

//新增日志
func CreateSysOperationLog(log entity.SysOperationLog) {
	// 插入单条操作日志记录到数据库
	Db.Create(&log)
}

//分页查询
func GetSysOperationLogList(Username, BeginTime, EndTime string, PageSize, PageNum int, ) (sysOperationLog []entity.SysOperationLog, count int64) {
	curDb := Db.Table("sys_operation_log")
	if Username != "" {
		curDb = curDb.Where("username = ?", Username)
	}
	if BeginTime != "" && EndTime != "" {
		curDb = curDb.Where("`create_time` BETWEEN ? AND ?", BeginTime, EndTime)
	}

	curDb.Count(&count)

	curDb.Limit(PageSize).Offset((PageNum - 1) * PageSize).Order("create_time desc").Find(&sysOperationLog)

	return sysOperationLog, count
}

func DeleteSysOperationLogById(dto entity.SysOperationLogIdDto) {

	Db.Delete(&entity.SysOperationLog{}, dto)
}

// BatchDeleteSysOperationLog 批量删除操作日志
func BatchDeleteSysOperationLog(dto entity.BatchDeleteSysOperationLogDto) {
	// 按ID列表批量删除（SQL中的IN条件）
	Db.Where("id in (?)", dto.Ids).Delete(&entity.SysOperationLog{})
}

// 清空操作日志
func CleanSysOperationLog() {
	Db.Exec("truncate table sys_operation_log")
}
