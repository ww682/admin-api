package entity

import (
	"admin-api/common/util"
)

// 数据库表中对应的列名为   //方便数据库维护时了解字段含义  // 用于指定该字段在 JSON 序列化或反序列化时的键名：
type SysAdmin struct {
	ID         uint       `gorm:"column:id;comment:'主键';primaryKey;NOT NULL"`
	PostId     int        `gorm:"column:post_id;comment:'岗位id'" json:"postId"`
	DeptId     int        `gorm:"column:dept_id;comment:'部门id'" json:"deptId"`
	Username   string     `gorm:"column:username;varchar(64);comment:'用户名'" json:"username"`
	Password   string     `gorm:"column:password;varchar(64);comment:'密码'" json:"password"`
	Status     int        `gorm:"column:status;default:1;comment:'帐号启用状态：1->启用,2->禁用';NOT NULL" json:"status"`
	Nickname   string     `gorm:"column:nickname;varchar(64);comment:'昵称'" json:"nickname"`
	Icon       string     `gorm:"column:icon;varchar(500);comment:'用户头像'" json:"icon"`
	Email      string     `gorm:"column:email;varchar(64);comment:'邮箱'" json:"email"`
	Phone      string     `gorm:"column:phone;varchar(64);comment:'手机号码'" json:"phone"`
	Note       string     `gorm:"column:note;varchar(500);comment:'备注'" json:"note"`
	CreateTime util.HTime `gorm:"column:create_time;comment:'创建时间'" json:"createTime"`
}

func (SysAdmin) TableName() string {
	return "sys_admin"
}

type JwtAdmin struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Icon     string `json:"icon"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Note     string `json:"note"`
}
type LoginDto struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
	Image    string `json:"image" validate:"required,min=4,max=6"`
	IdKey    string `json:"idKey" validate:"required"`
}

// AddSysAdminDto 新增参数
type AddSysAdminDto struct {
	PostId   int    `validate:"required"`
	RoleId   uint   `validate:"required"`
	DeptId   int    `validate:"required"`
	Username string `validate:"required"`
	Password string `validate:"required"`
	Nickname string `validate:"required"`
	Phone    string `validate:"required"`
	Email    string `validate:"required"`
	Note     string `validate:"required"`
	Status   int    `validate:"required"` // 状态：1->启用,2->禁用
}
type SysAdminInfo struct {
	ID       uint   `json:"id"`       // ID
	Username string `json:"username"` // 用户名
	Nickname string `json:"nickname"` // 昵称
	Status   int    `json:"status"`   // 状态：1->启用,2->禁用
	PostId   int    `json:"postId"`   // 岗位id
	DeptId   int    `json:"deptId"`   // 部门id
	RoleId   uint   `json:"roleId" `  // 角色id
	Email    string `json:"email"`    // 邮箱
	Phone    string `json:"phone"`    // 手机号
	Note     string `json:"note"`     // 备注
}
type UpdateSysAdminDto struct {
	Id       uint   // ID
	PostId   int    // 岗位id
	DeptId   int    // 部门id
	RoleId   uint   // 角色id
	Username string // 用户名
	Nickname string // 昵称
	Phone    string // 手机号
	Email    string // 邮箱
	Note     string // 备注
	Status   int    // 状态：1->启用,2->禁用
}

// Id参数
type SysAdminIdDto struct {
	Id uint `json:"id"` // ID
}
type UpdateSysAdminStatusDto struct {
	Id     uint // ID
	Status int  // 状态：1->启用,2->禁用
}
type ResetSysAdminPasswordDto struct {
	Id       uint   // ID
	Password string //密码
}

// 修改个人信息参数
type UpdatePersonalDto struct {
	Id       uint   //ID
	Icon     string // 头像
	Username string `validate:"required"` //用户名
	Nickname string `validate:"required"` // 昵称
	Phone    string `validate:"required"` // 电话
	Email    string `validate:"required"`
	Note     string `validate:"required"`
}

// 修改个人密码
type UpdatePersonalPasswordDto struct {
	Id            uint   //ID
	Password      string `validate:"required"` // 密码
	NewPassword   string `validate:"required"` // 新密码
	ResetPassword string `validate:"required"` // 重复密码

}
type SysAdminVo struct {
	ID         uint       `json:"id"`         // ID
	Username   string     `json:"username"`   // 用户名
	Nickname   string     `json:"nickname"`   // 昵称
	Status     int        `json:"status"`     // 状态：1->启用,2->禁用
	PostId     int        `json:"postId"`     // 岗位id
	DeptId     int        `json:"deptId"`     // 部门id
	RoleId     uint       `json:"roleId" `    // 角色id
	PostName   string     `json:"postName"`   // 岗位名称
	DeptName   string     `json:"deptName"`   // 部门名称
	RoleName   string     `json:"roleName"`   // 角色名称
	Icon       string     `json:"icon"`       // 头像
	Email      string     `json:"email"`      // 邮箱
	Phone      string     `json:"phone"`      // 电话
	Note       string     `json:"note"`       // 备注
	CreateTime util.HTime `json:"createTime"` // 创建时间
}

type SysAdminRole struct {
	AdminId uint `gorm:"column:admin_id;comment:'管理员id';NOT NULL" json:"adminId"`
	RoleId  uint `gorm:"column:role_id;comment:'角色id';NOT NULL" json:"roleId"`
}
