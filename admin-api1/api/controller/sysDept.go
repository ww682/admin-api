package controller

import (
	"admin-api/api/entity"
	"admin-api/api/service"
	"github.com/gin-gonic/gin"
)

var dept entity.SysDept

// GetSysDeptList 查询部门列表
// @Summary 查询部门列表
// @Description 根据部门名称和状态查询部门列表
// @Tags 部门管理
// @Accept  json
// @Produce  json
// @Param deptName query string false "部门名称"
// @Param deptStatus query int false "部门状态 1:正常 2:停用"
// @Success 200 {object} result.Result "成功"
// @Router /api/dept/list [get]
func GetSysDeptList(c *gin.Context) {
	_ = c.ShouldBind(dept)
	service.SysDeptService.GetSysDeptList(c, dept.DeptName, dept.DeptStatus)
}

// GetSysDeptById 根据ID查询部门
// @Summary 根据ID查询部门
// @Description 根据ID查询部门信息
// @Tags 部门管理
// @Accept  json
// @Produce  json
// @Param id query int true "部门ID"
// @Success 200 {object} result.Result "成功"
// @Router /api/dept/id [get]
func GetSysDeptById(c *gin.Context) {
	_ = c.ShouldBind(&dept)
	service.SysDeptService.GetSysDeptById(c, dept.ID)
}

// GetSysDeptByName 根据名称查询部门
// @Summary 根据名称查询部门
// @Description 根据名称查询部门信息
// @Tags 部门管理
// @Accept  json
// @Produce  json
// @Param deptName query string true "部门名称"
// @Success 200 {object} result.Result "成功"
// @Router /api/dept/name [get]
func GetSysDeptByName(c *gin.Context) {
	_ = c.ShouldBind(&dept)
	service.SysDeptService.GetSysDeptByName(c, dept.DeptName)
}

// CreateSysDept 创建部门
// @Summary 创建部门
// @Description 创建新的部门
// @Tags 部门管理
// @Accept  json
// @Produce  json
// @Param dept body entity.SysDept true "部门信息"
// @Success 200 {object} result.Result "成功"
// @Router /api/dept/add [post]
func CreateSysDept(c *gin.Context) {
	_ = c.ShouldBind(&dept)
	service.SysDeptService.CreateSysDept(c, dept)
}

// DeleteSysDeptById 删除部门
// @Summary 删除部门
// @Description 根据ID删除部门
// @Tags 部门管理
// @Accept  json
// @Produce  json
// @Param id body entity.SysDeptIdDto true "部门ID"
// @Success 200 {object} result.Result "成功"
// @Router /api/dept/delete [delete]
func DeleteSysDeptById(c *gin.Context) {
	var dto entity.SysDeptIdDto
	_ = c.ShouldBind(&dto)
	service.SysDeptService.DeleteSysDeptById(c, dto)
}

// GetSysDeptSelectList 获取部门下拉列表
// @Summary 获取部门下拉列表
// @Description 获取所有正常状态的部门下拉列表
// @Tags 部门管理
// @Accept  json
// @Produce  json
// @Success 200 {object} result.Result "成功"
// @Router /api/dept/select [get]
func GetSysDeptSelectList(c *gin.Context) {
	service.SysDeptService.GetSysDeptSelectList(c)
}

// UpdateSysDept 更新部门
// @Summary 更新部门
// @Description 更新部门信息
// @Tags 部门管理
// @Accept  json
// @Produce  json
// @Param dept body entity.SysDept true "部门信息"
// @Success 200 {object} result.Result "成功"
// @Router /api/dept/update [put]
func UpdateSysDept(c *gin.Context) {
	_ = c.ShouldBind(&dept)
	service.SysDeptService.UpdateSysDept(c, dept)
}

// GetSysAdminByDeptId 根据部门id查询部门下的所有管理员
// @Summary 根据部门id查询部门下的所有管理员
// @Description 根据部门id查询部门下的所有管理员
// @Tags 部门管理
// @Accept  json
// @Produce  json
// @Param id query uint true "部门id"
// @Success 200 {object} []entity.SysAdmin
// @Router /api/dept/admin [get]
func GetSysAdminByDeptId(c *gin.Context) {
	var id uint
	_ = c.ShouldBind(&id)
	service.SysDeptService.GetSysAdminByDeptId(c, id)
}
