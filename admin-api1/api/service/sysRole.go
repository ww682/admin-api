package service

import (
	"admin-api/api/dao"
	"admin-api/api/entity"
	"admin-api/common/result"
	"github.com/gin-gonic/gin"
)

type SysRoleService interface {
	GetSysRoleByName(c *gin.Context, roleName string)
	GetSysRoleByKey(c *gin.Context, roleKey string)
	CreateSysRole(c *gin.Context, sysRole entity.SysRole)
	GetSysRoleById(c *gin.Context, id uint)
	UpdateSysRole(c *gin.Context, dto entity.UpdateSysRoleDto)
	DeleteSysRoleById(c *gin.Context, dto entity.SysRoleIdDto)
	UpdateSysRoleStatus(c *gin.Context, dto entity.UpdateSysRoleStatusDto)
	GetSysRoleList(c *gin.Context, dto entity.SysRolePageDto)
	GetSysRoleSelectList(c *gin.Context, )
	AssignPremessions(c *gin.Context, RoleMenu entity.RoleMenu)
	GetSysRoleMenuList(c *gin.Context, Id uint)
}
type SysRoleServiceImpl struct {
}

func (s SysRoleServiceImpl) GetSysRoleByName(c *gin.Context, roleName string) {
	result.Success(c, dao.GetSysRoleByName(roleName))
}
func (s SysRoleServiceImpl) GetSysRoleByKey(c *gin.Context, roleKey string) {
	result.Success(c, dao.GetSysRoleByKey(roleKey))
}
func (s SysRoleServiceImpl) GetSysRoleById(c *gin.Context, id uint) {
	result.Success(c, dao.GetSysRoleById(id))
}
func (s SysRoleServiceImpl) CreateSysRole(c *gin.Context, sysRole entity.SysRole) {
	result.Success(c, dao.CreateSysRole(sysRole))
}
func (s SysRoleServiceImpl) UpdateSysRole(c *gin.Context, dto entity.UpdateSysRoleDto) {
	result.Success(c, dao.UpdateSysRole(dto))
}
func (s SysRoleServiceImpl) DeleteSysRoleById(c *gin.Context, dto entity.SysRoleIdDto) {
	result.Success(c, dao.DeleteSysRoleById(dto))
}
func (s SysRoleServiceImpl) UpdateSysRoleStatus(c *gin.Context, dto entity.UpdateSysRoleStatusDto) {
	result.Success(c, dao.UpdateSysRoleStatus(dto))
}

func (s SysRoleServiceImpl) GetSysRoleList(c *gin.Context, dto entity.SysRolePageDto) {
	result.Success(c, dao.GetSysRoleList(dto))
}

func (s SysRoleServiceImpl) GetSysRoleSelectList(c *gin.Context) {
	result.Success(c, dao.GetSysRoleSelectList())
}
func (s SysRoleServiceImpl) AssignPremessions(c *gin.Context, RoleMenu entity.RoleMenu) {
	result.Success(c, dao.AssignPremessions(RoleMenu))
}

func (s SysRoleServiceImpl) GetSysRoleMenuList(c *gin.Context, Id uint) {
	result.Success(c, dao.GetSysRoleMenuList(Id))
}

var SysRole SysRoleService = &SysRoleServiceImpl{}
