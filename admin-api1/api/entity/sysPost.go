package entity

import (
	"admin-api/common/util"
)

type SysPost struct {
	ID         uint       `gorm:"column:id;comment:'主键';primaryKey;NOT NUll" json:"id"`
	CreateTime util.HTime `gorm:"column:create_time;comment:'创建时间'" json:"createTime"`
	PostCode   string     `gorm:"column:post_code;varchar(64);comment:'岗位编码';NOT NUll" json:"postCode"`
	PostName   string     `gorm:"column:post_name;varchar(64);comment:'岗位名称';NOT NUll" json:"postName"`
	PostStatus int        `gorm:"column:status;default:1;comment:'状态：1->正常,2->停用';NOT NULL" json:"status"`
	Remark     string     `gorm:"column:remark;varchar(500);comment:'备注'" json:"remark"`
}

func (SysPost) TableName() string {
	return "sys_post"
}

//修改状态参数
type UpdateSysPostStatusDto struct {
	ID     uint `json:"id" validate:"required"`
	Status int  `json:"status" validate:"required"`
}
type SysPostDto struct {
	Id uint `json:"id"`
}

//删除岗位
type DeleteSysPostDto struct {
	Ids []uint
}

//岗位下拉列表
type SysPostSelectDto struct {
	ID       uint   `json:"id"`
	PostName string `json:"postName"`
}

//分页查询请求参数
type SysPostPageDto struct {
	PostCode   string `json:"postCode" form:"postCode"`
	PostName   string `json:"postName" form:"postName"`
	PostStatus int    `json:"postStatus" form:"postStatus"`
	PageNum    int    `json:"pageNum" form:"pageNum"`
	PageSize   int    `json:"pageSize" form:"pageSize"`
}
type SysPostPageResult struct {
	Total    int64     `json:"total"`
	PageNum  int       `json:"pageNum"`
	PageSize int       `json:"pageSize"`
	List     []SysPost `json:"list"`
}
