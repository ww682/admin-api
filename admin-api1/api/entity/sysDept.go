package entity

import "admin-api/common/util"

type SysDept struct {
	ID         uint       `gorm:"column:id;comment:'主键';primaryKey;NOT NUll" json:"id"`
	ParentId   uint       `gorm:"column:parent_id;comment:'父id'" json:"parentId"`
	DeptType   uint       `gorm:"column:dept_type;comment:'部门类型（1->公司, 2->中心，3->部门）';NOT NULL" json:"deptType"`
	DeptName   string     `gorm:"column:dept_name;varchar(30);comment:'部门名称';NOT NULL" json:"deptName"`
	DeptStatus int        `gorm:"column:dept_status;default:1;comment:'部门状态（1->正常 2->停用）'" json:"deptStatus"`
	CreateTime util.HTime `gorm:"column:create_time;comment:'创建时间'" json:"createTime"`
	Children   []SysDept  `json:"children" gorm:"-"`
}

func (SysDept) TableName() string {
	return "sys_dept"
}

type SysDeptIdDto struct {
	ID uint `json:"id"`
}

type SysDeptVo struct {
	Id       uint   `json:"id"`
	ParentId uint   `json:"parentId"`
	Label    string `json:"label"`
}
