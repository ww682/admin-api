package service

import (
	"admin-api/api/dao"
	"admin-api/api/entity"
	"admin-api/common/result"
	"github.com/gin-gonic/gin"
)

type ISysPostService interface {
	CreateSysPost(c *gin.Context, sysPost entity.SysPost)
	GetSysPostById(c *gin.Context, Id int)
	UpdateSysPost(c *gin.Context, sysPost entity.SysPost)
	DeleteSysPostById(c *gin.Context, dto entity.SysPostDto)
	BatchDeleteSysPost(c *gin.Context, dto entity.DeleteSysPostDto)
	UpdateSysPostStatus(c *gin.Context, dto entity.UpdateSysPostStatusDto)
	GetSysPostList(c *gin.Context, dto entity.SysPostPageDto)
	QuerySysPostVoList(c *gin.Context)
}
type SysPostServiceImpl struct{}

// 岗位下拉列表
func (s SysPostServiceImpl) QuerySysPostVoList(c *gin.Context) {
	result.Success(c, dao.GetSysPostSelectList())
}

// 分页查询岗位列表
func (s SysPostServiceImpl) GetSysPostList(c *gin.Context, dto entity.SysPostPageDto) {
	// 设置默认分页参数
	if dto.PageSize <= 0 {
		dto.PageSize = 10
	}
	if dto.PageNum <= 0 {
		dto.PageNum = 1
	}

	sysPost := dao.GetSysPostList(dto)
	result.Success(c, sysPost)
}

// 修改岗位状态
func (s SysPostServiceImpl) UpdateSysPostStatus(c *gin.Context, dto entity.UpdateSysPostStatusDto) {
	dao.UpdateSysPostStatus(dto)
	result.Success(c, true)
}

// 批量删除
func (s SysPostServiceImpl) BatchDeleteSysPost(c *gin.Context, dto entity.DeleteSysPostDto) {
	dao.DeleteSysPostByIds(dto)
	result.Success(c, true)
}

// 根据id删除岗位
func (s SysPostServiceImpl) DeleteSysPostById(c *gin.Context, dto entity.SysPostDto) {
	dao.DeleteSysPostById(dto)
	result.Success(c, true)
}

// 修改岗位

func (s SysPostServiceImpl) UpdateSysPost(c *gin.Context, sysPost entity.SysPost) {
	result.Success(c, dao.UpdateSysPost(sysPost))
}

// 根据id查询岗位
func (s SysPostServiceImpl) GetSysPostById(c *gin.Context, Id int) {
	result.Success(c, dao.SysPostById(uint(int(Id))))
}

// 新增岗位

func (s SysPostServiceImpl) CreateSysPost(c *gin.Context, sysPost entity.SysPost) {
	bool := dao.CreateSysPost(sysPost)
	if !bool {
		result.Failed(c, int(result.ApiCode.POSTALREADYEXISTS), result.ApiCode.GetMessage(result.ApiCode.POSTALREADYEXISTS), nil)
		return
	}
	result.Success(c, true)
}

var sysPostService = SysPostServiceImpl{}

func SysPostService() ISysPostService {
	return &sysPostService
}
