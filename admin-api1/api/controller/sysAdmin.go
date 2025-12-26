package controller

import (
	"admin-api/api/entity"
	"admin-api/api/service"
	"github.com/gin-gonic/gin"
)

// Login
// @Summary 用户登录接口
// @Produce json
// @Description 用户登录接口
// @Param data body entity.LoginDto true "data"
// @Success 200 {object} result.Result
// @router /api/login [post]
func Login(c *gin.Context) {
	var dto entity.LoginDto
	_ = c.ShouldBindJSON(&dto)
	service.SysAdminService.Login(c, dto)
}

// CreateSysAdmin
// @Summary 新增用户
// @Produce json
// @Description 新增用户
// @Param data body entity.AddSysAdminDto true "data"
// @Success 200 {object} result.Result
// @router /api/admin [post]
func CreateSysAdmin(c *gin.Context) {
	var dto entity.AddSysAdminDto
	_ = c.ShouldBindJSON(&dto)
	service.SysAdminService.CreateSysAdmin(c, dto)
}

// GetSysAdminInfo
// @Summary 根据id查询用户信息
// @Produce json
// @Description 根据id查询用户信息
// @Param id query int true "id"
// @Success 200 {object} result.Result
// @router /api/admin/info [get]
func GetSysAdminInfo(c *gin.Context) {
	var dto int
	_ = c.ShouldBindQuery(&dto)
	service.SysAdminService.GetSysAdminInfo(c, dto)
}

// UpdateSysAdmin
// @Summary 修改用户
// @Produce json
// @Description 修改用户
// @Param data body entity.UpdateSysAdminDto true "data"
// @Success 200 {object} result.Result
// @router /api/admin [put]
func UpdateSysAdmin(c *gin.Context) {
	var dto entity.UpdateSysAdminDto
	_ = c.ShouldBindJSON(&dto)
	service.SysAdminService.UpdateSysAdmin(c, dto)
}

// DeleteSysAdminById
// @Summary 根据id删除用户
// @Produce json
// @Description 根据id删除用户
// @Param data body entity.SysAdminIdDto true "data"
// @Success 200 {object} result.Result
// @router /api/admin [delete]
func DeleteSysAdminById(c *gin.Context) {
	var dto entity.SysAdminIdDto
	_ = c.ShouldBindJSON(&dto)
	service.SysAdminService.DeleteSysAdminById(c, dto)
}

// UpdateSysAdminStatus
// @Summary 修改用户状态
// @Produce json
// @Description 修改用户状态
// @Param data body entity.UpdateSysAdminStatusDto true "data"
// @Success 200 {object} result.Result
// @router /api/admin/status [put]
func UpdateSysAdminStatus(c *gin.Context) {
	var dto entity.UpdateSysAdminStatusDto
	_ = c.ShouldBindJSON(&dto)
	service.SysAdminService.UpdateSysAdminStatus(c, dto)
}

// ResetSysAdminPassword
// @Summary 重置密码
// @Produce json
// @Description 重置密码
// @Param data body entity.ResetSysAdminPasswordDto true "data"
// @Success 200 {object} result.Result
// @router /api/admin/password [put]
func ResetSysAdminPassword(c *gin.Context) {
	var dto entity.ResetSysAdminPasswordDto
	_ = c.ShouldBindJSON(&dto)
	service.SysAdminService.ResetSysAdminPassword(c, dto)
}

// GetSysAdminList
// @Summary 分页查询用户列表
// @Produce json
// @Description 分页查询用户列表
// @Param pageSize query int false "pageSize"
// @Param pageNum query int false "pageNum"
// @Param username query string false "username"
// @Param status query string false "status"
// @Param beginTime query string false "beginTime"
// @Param endTime query string false "endTime"
// @Success 200 {object} result.Result
// @router /api/admin/list [get]
func GetSysAdminList(c *gin.Context) {
	var pageSize, pageNum int
	var username, status, beginTime, endTime string
	_ = c.ShouldBindQuery(&pageSize)
	_ = c.ShouldBindQuery(&pageNum)
	_ = c.ShouldBindQuery(&username)
	_ = c.ShouldBindQuery(&status)
	_ = c.ShouldBindQuery(&beginTime)
	_ = c.ShouldBindQuery(&endTime)
	service.SysAdminService.GetSysAdminList(c, pageSize, pageNum, username, status, beginTime, endTime)
}

// UpdatePersonal
// @Summary 修改个人信息
// @Produce json
// @Description 修改个人信息
// @Param data body entity.UpdatePersonalDto true "data"
// @Success 200 {object} result.Result
// @router /api/admin/personal [put]
func UpdatePersonal(c *gin.Context) {
	var dto entity.UpdatePersonalDto
	_ = c.ShouldBindJSON(&dto)
	service.SysAdminService.UpdatePersonal(c, dto)
}

// UpdatePersonalPassword
// @Summary 修改个人密码
// @Produce json
// @Description 修改个人密码
// @Param data body entity.UpdatePersonalPasswordDto true "data"
// @Success 200 {object} result.Result
// @router /api/admin/personal/password [put]
func UpdatePersonalPassword(c *gin.Context) {
	var dto entity.UpdatePersonalPasswordDto
	_ = c.ShouldBindJSON(&dto)
	service.SysAdminService.UpdatePersonalPassword(c, dto)
}
