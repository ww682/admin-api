package dao

import (
	"admin-api/api/entity"
	"admin-api/common/util"
	. "admin-api/pkg/db"
	"time"
)

//根据部门名称查询
func GetSysDeptByName(deptName string) (sysDept entity.SysDept) {
	Db.Where("dept_name = ?", deptName).First(&sysDept)
	return sysDept
}

//根据部门id查询
func GetSysDeptById(id uint) (sysDept entity.SysDept) {
	Db.Where("id = ?", id).First(&sysDept)
	return sysDept
}

//创建部门
func CreateSysDept(sysDept entity.SysDept) bool {
	existingSysDeptByName := GetSysDeptByName(sysDept.DeptName)
	if existingSysDeptByName.ID != 0 {
		return false
	}
	existingSysDeptById := GetSysDeptById(sysDept.ID)
	if existingSysDeptById.ID != 0 {
		return false
	}
	addSysDept := entity.SysDept{
		DeptName:   sysDept.DeptName,
		DeptStatus: sysDept.DeptStatus,
		DeptType:   sysDept.DeptType,
		ParentId:   sysDept.ParentId,
		CreateTime: util.HTime{Time: time.Now()},
		ID:         sysDept.ID,
	}
	tx := Db.Save(&addSysDept)
	if tx.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

//根据ID删除部门
func DeleteSysDeptById(sysDeptId entity.SysDeptIdDto) bool {
	sysAdmin := GetSysAdminByDeptId(sysDeptId.ID)
	if sysAdmin != nil {
		return false
	}
	Db.Delete(&entity.SysDept{}, sysDeptId.ID)
	if Db.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

//部门下拉列表
func GetSysDeptSelectList() (sysDeptVo []entity.SysDeptVo) {
	var sysDepts []entity.SysDept
	Db.Model(&entity.SysDept{}).Where("dept_status = ?", 1).Find(&sysDepts)

	for _, dept := range sysDepts {
		sysDeptVo = append(sysDeptVo, entity.SysDeptVo{
			Id:       dept.ID,
			ParentId: dept.ParentId,
			Label:    dept.DeptName,
		})
	}
	return sysDeptVo
}

//修改部门
func UpdateSysDept(dept entity.SysDept) (sysDept entity.SysDept) {
	Db.Where("id = ?", dept.ID).First(&sysDept)
	sysDept.DeptName = dept.DeptName
	sysDept.DeptStatus = dept.DeptStatus
	sysDept.DeptType = dept.DeptType
	sysDept.ParentId = dept.ParentId
	Db.Save(&sysDept)
	return sysDept
}

//查询部门成员
func GetSysAdminByDeptId(id uint) (sysAdmin []entity.SysAdmin) {
	Db.Where("dept_id = ?", id).Find(&sysAdmin)
	return sysAdmin
}

//查询部门列表
func GetSysDeptList(DeptName string, DeptStatus string) (sysDept []entity.SysDept) {
	db := Db.Model(&entity.SysDept{})
	// 根据部门名称模糊查询
	if DeptName != "" {
		db = db.Where("dept_name LIKE ?", "%"+DeptName+"%")
	}
	// 根据部门状态查询
	if DeptStatus != "" {
		db = db.Where("dept_status = ?", DeptStatus)
	}
	db.Find(&sysDept)
	return sysDept

}
