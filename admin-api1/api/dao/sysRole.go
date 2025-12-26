package dao

import (
	"admin-api/api/entity"
	"admin-api/common/util"
	. "admin-api/pkg/db"
	"time"
)

// 通过名字名称查询角色
func GetSysRoleByName(roleName string) (sysRole entity.SysRole) {
	Db.Where("role_name = ?", roleName).First(&sysRole)
	return sysRole
}

//根据角色key查询
func GetSysRoleByKey(roleKey string) (sysRole entity.SysRole) {
	Db.Where("role_key = ?", roleKey).First(&sysRole)
	return sysRole
}

//新增角色
func CreateSysRole(sysRole entity.SysRole) bool {
	existingSysRole := GetSysRoleByName(sysRole.RoleName)
	if existingSysRole.ID != 0 {
		return false
	}
	existingSysRole = GetSysRoleByKey(sysRole.RoleKey)
	if existingSysRole.ID != 0 {
		return false
	}
	AddsRole := &entity.SysRole{
		RoleName:    sysRole.RoleName,
		RoleKey:     sysRole.RoleKey,
		Description: sysRole.Description,
		Status:      sysRole.Status,
		CreateTime:  util.HTime{Time: time.Now()},
	}
	tx := Db.Save(&AddsRole)
	if tx.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

//根据id获取详情
func GetSysRoleById(id uint) (sysRole entity.SysRole) {
	Db.Where("id = ?", id).First(&sysRole)
	return sysRole
}

//修改角色
func UpdateSysRole(dto entity.UpdateSysRoleDto) (sysRole entity.SysRole) {
	Db.Where("id = ?", dto.Id).First(&sysRole)
	sysRole.RoleName = dto.RoleName
	sysRole.RoleKey = dto.RoleKey
	sysRole.Description = dto.Description
	sysRole.Status = dto.Status
	tx := Db.Save(&sysRole)
	if tx.RowsAffected > 0 {
		return sysRole
	}
	return sysRole
}

//根据id删除角色
func DeleteSysRoleById(dto entity.SysRoleIdDto) bool {
	Db.Delete(&entity.SysRole{}, dto.Id)
	if Db.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

//修改角色状态
func UpdateSysRoleStatus(dto entity.UpdateSysRoleStatusDto) bool {
	var sysRole entity.SysRole
	Db.Where("id = ?", &sysRole)
	sysRole.Status = dto.Status
	tx := Db.Save(&sysRole)
	if tx.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

//分页查询角色
func GetSysRoleList(dto entity.SysRolePageDto) (r entity.SysRolePageResult) {
	var sysRoles []entity.SysRole
	db := Db.Model(&entity.SysRole{})
	// 根据角色名称模糊查询
	if dto.RoleName != "" {
		db = db.Where("role_name LIKE ?", "%"+dto.RoleName+"%")
	}
	// 根据角色key模糊查询
	if dto.RoleKey != "" {
		db = db.Where("role_key LIKE ?", "%"+dto.RoleKey+"%")
	}
	// 根据状态查询
	if dto.Status != 0 {
		db = db.Where("status = ?", dto.Status)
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
	db.Offset(offset).Limit(pageSize).Find(&sysRoles)
	r.List = sysRoles
	r.PageNum = pageNum
	r.PageSize = pageSize
	return r
}

//角色下拉列表
func GetSysRoleSelectList() (sysRoleSelectList []entity.SysRoleVo) {
	Db.Table("sys_role").Scan(&sysRoleSelectList)
	return sysRoleSelectList

}

//分配权限
func AssignPremessions(RoleMenu entity.RoleMenu) (err error) {
	// 先删除角色原有的权限
	Db.Where("role_id = ?", RoleMenu.Id).Delete(&entity.SysRoleMenu{})

	// 批量插入新的权限
	var roleMenus []entity.SysRoleMenu
	for _, menuId := range RoleMenu.MenuIds {
		roleMenus = append(roleMenus, entity.SysRoleMenu{
			RoleId: RoleMenu.Id,
			MenuId: menuId,
		})
	}

	if len(roleMenus) > 0 {
		err = Db.Create(&roleMenus).Error
	}

	return err
}

//根据角色id查询菜单数据
func GetSysRoleMenuList(Id uint) (sysRoleMenus []entity.IdVo) {
	Db.Table("sys_menu").Joins("left join sys_role_menu on sys_menu.id = sys_role_menu.menu_id").Where("sys_role_menu.role_id = ?", Id).Find(&sysRoleMenus)
	return sysRoleMenus
}
