package controller

import (
	"admin-api/api/entity"
	"admin-api/api/service"
	"github.com/gin-gonic/gin"
)

var role entity.AddSysRoleDto

// CreateSysRole 新增角色
// @Summary 新增角色接口
// @Produce json
// @Description 新增角色接口
// @Param data body entity.AddSysRoleDto true "data"
// @Success 200 {object} result.Result
// @router /api/role/add [post]
func CreateSysRole(c *gin.Context) {
	var dto entity.SysRole
	_ = c.ShouldBind(&role)
	service.SysRole.CreateSysRole(c, dto)
}

// GetSysRoleById 根据id查询角色
// @Summary 根据id查询角色接口
// @Produce json
// @Description 根据id查询角色接口
// @Param id path int true "id"
// @Success 200 {object} result.Result
// @router /api/role/getById [get]
func GetSysRoleById(c *gin.Context) {
	var dto entity.SysRoleIdDto
	_ = c.ShouldBind(&dto)
	service.SysRole.GetSysRoleById(c, dto.Id)
}

// UpdateSysRole 修改角色
// @Summary 修改角色接口
// @Produce json
// @Description 修改角色接口
// @Param UpdateSysRoleDto body entity.UpdateSysRoleDto true "UpdateSysRoleDto"
// @Success 200 {object} result.Result
// @Router /api/role/update [post]
func UpdateSysRole(c *gin.Context) {
	var dto entity.UpdateSysRoleDto
	_ = c.ShouldBind(&dto)
	service.SysRole.UpdateSysRole(c, dto)
}

// DeleteSysRoleById 根据id删除角色
// @Summary 删除角色接口
// @Produce json
// @Description 删除角色接口
// @Param SysRoleIdDto body entity.SysRoleIdDto true "SysRoleIdDto"
// @Success 200 {object} result.Result
// @Router /api/role/deleteById  [delete]
func DeleteSysRoleById(c *gin.Context) {
	var dto entity.SysRoleIdDto
	_ = c.ShouldBind(&dto)
	service.SysRole.DeleteSysRoleById(c, dto)
}

// UpdateSysRoleStatus 修改角色状态
// @Summary 修改角色状态接口
// @Produce json
// @Description 修改角色状态接口
// @Param UpdateSysRoleStatusDto body entity.UpdateSysRoleStatusDto true "UpdateSysRoleStatusDto"
// @Success 200 {object} result.Result
// @Router /api/v1/sysRole/updateSysRoleStatus [post]
func UpdateSysRoleStatus(c *gin.Context) {
	var dto entity.UpdateSysRoleStatusDto
	_ = c.ShouldBind(&dto)
	service.SysRole.UpdateSysRoleStatus(c, dto)
}

// GetSysRoleList 获取角色列表接口
// @Summary 获取角色列表接口
// @Produce json
// @Description 分页获取角色列表接口
// @Tags 角色管理
// @Param roleName query string false "角色名称"
// @Param roleKey query string false "角色权限字符串"
// @Param status query int false "角色状态"
// @Param pageNum query int false "页码"
// @Param pageSize query int false "每页数量"
// @Success 200 {object} result.Result{data=entity.SysRolePageResult}
// @Router /api/role/list [get]
func GetSysRoleList(c *gin.Context) {
	var dto entity.SysRolePageDto
	_ = c.ShouldBind(&dto)
	service.SysRole.GetSysRoleList(c, dto)
}

// GetSysRoleSelectList 获取角色下拉列表
// @Summary 获取角色下拉列表
// @Produce json
// @Description 获取角色下拉列表接口
// @Tags 角色管理
// @Success 200 {object} result.Result{data=[]entity.SysRoleVo}
// @Router /api/role/select [get]
func GetSysRoleSelectList(c *gin.Context) {
	service.SysRole.GetSysRoleSelectList(c)
}

// AssignPremessions 分配权限
// @Summary 分配权限接口
// @Produce json
// @Description 为角色分配菜单权限
// @Tags 角色管理
// @Param RoleMenu body entity.RoleMenu true "角色菜单权限信息"
// @Success 200 {object} result.Result
// @Router /api/role/assignPremissions [post]
func AssignPremessions(c *gin.Context) {
	var RoleMenu entity.RoleMenu
	_ = c.ShouldBind(&RoleMenu)
	service.SysRole.AssignPremessions(c, RoleMenu)
}

// GetSysRoleMenuList 获取角色菜单列表
// @Summary 获取角色菜单列表
// @Produce json
// @Description 根据角色ID获取菜单列表
// @Tags 角色管理
// @Param id path int true "角色ID"
// @Success 200 {object} result.Result{data=[]entity.IdVo}
// @Router /api/role/menuList/{id} [get]
func GetSysRoleMenuList(c *gin.Context) {
	var Id uint
	_ = c.ShouldBind(&Id)
	service.SysRole.GetSysRoleMenuList(c, Id)
}
