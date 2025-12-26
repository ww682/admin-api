package dao

import (
	"admin-api/api/entity"
	"admin-api/common/util"
	. "admin-api/pkg/db"
	"time"
)

//根据岗位编号来查询
func SysPostByCode(postCode string) (sysPost entity.SysPost) {
	Db.Where("post_code = ?", postCode).First(&sysPost)
	return sysPost
}

//根据岗位名称来查询
func SysPostByName(postName string) (sysPost entity.SysPost) {
	Db.Where("post_name = ?", postName).First(&sysPost)
	return sysPost
}

//根据id来查询岗位
func SysPostById(id uint) (sysPost entity.SysPost) {
	Db.Where("id = ?", id).First(&sysPost)
	return sysPost
}

//新增岗位
func CreateSysPost(sysPost entity.SysPost) bool {
	existingPostByCode := SysPostByCode(sysPost.PostCode)
	if existingPostByCode.ID != 0 {
		return false
	}
	existingPostByName := SysPostByName(sysPost.PostName)
	if existingPostByName.ID != 0 {
		return false
	}
	addSysPost := entity.SysPost{
		PostCode:   sysPost.PostCode,
		PostName:   sysPost.PostName,
		PostStatus: sysPost.PostStatus,
		Remark:     sysPost.Remark,
		CreateTime: util.HTime{Time: time.Now()},
	}
	tx := Db.Save(&addSysPost)
	if tx.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

//修改岗位信息
func UpdateSysPost(post entity.SysPost) (sysPost entity.SysPost) {
	Db.Where("id = ?", post.ID).First(&sysPost)
	sysPost.PostCode = post.PostCode
	sysPost.PostName = post.PostName
	sysPost.PostStatus = post.PostStatus
	if post.Remark != "" {
		sysPost.Remark = post.Remark
	}
	Db.Save(&sysPost)
	return sysPost
}

//id删除岗位
func DeleteSysPostById(dto entity.SysPostDto) bool {
	Db.Delete(&entity.SysPost{}, dto.Id)
	if Db.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

//根据ID做批量删除
func DeleteSysPostByIds(dto entity.DeleteSysPostDto) bool {
	Db.Delete(&entity.SysPost{}, dto.Ids)
	if Db.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

//修改岗位状态
func UpdateSysPostStatus(dto entity.UpdateSysPostStatusDto) {
	Db.Model(&entity.SysPost{}).Where("id = ?", dto.ID).Update("status", dto.Status)
}

//分页查询岗位列表
func GetSysPostList(dto entity.SysPostPageDto) (r entity.SysPostPageResult) {
	var sysPosts []entity.SysPost
	db := Db.Model(&entity.SysPost{})
	// 根据岗位编码模糊查询
	if dto.PostCode != "" {
		db = db.Where("post_code LIKE ?", "%"+dto.PostCode+"%")
	}
	// 根据岗位名称模糊查询
	if dto.PostName != "" {
		db = db.Where("post_name LIKE ?", "%"+dto.PostName+"%")
	}
	// 根据岗位状态查询
	if dto.PostStatus != 0 {
		db = db.Where("status = ?", dto.PostStatus)
	}
	// 查询总数
	db.Count(&r.Total)
	// 分页查询
	pageNum := dto.PageNum
	pageSize := dto.PageSize
	if pageNum <= 0 {
		pageNum = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (pageNum - 1) * pageSize
	db.Offset(offset).Limit(pageSize).Find(&sysPosts)
	r.List = sysPosts
	r.PageNum = pageNum
	r.PageSize = pageSize
	return r
}

//岗位下拉列表
func GetSysPostSelectList() (sysPostVo []entity.SysPostSelectDto) {
	var sysPosts []entity.SysPost
	Db.Model(&entity.SysPost{}).Where("status = ?", 1).Find(&sysPosts)

	for _, post := range sysPosts {
		sysPostVo = append(sysPostVo, entity.SysPostSelectDto{
			ID:       post.ID,
			PostName: post.PostName,
		})
	}
	return sysPostVo
}
