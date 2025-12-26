package service

import (
	"admin-api/api/dao"
	"admin-api/api/entity"
	"admin-api/common/result"
	"github.com/gin-gonic/gin"
	"strconv"
)

type ISysDeptService interface {
	GetSysDeptByName(c *gin.Context, deptName string)
	GetSysDeptById(c *gin.Context, id uint)
	CreateSysDept(c *gin.Context, dept entity.SysDept) bool
	DeleteSysDeptById(c *gin.Context, dto entity.SysDeptIdDto) bool
	GetSysDeptSelectList(c *gin.Context) (sysDeptVo []entity.SysDeptVo)
	UpdateSysDept(c *gin.Context, dept entity.SysDept) (sysDept entity.SysDept)
	GetSysAdminByDeptId(c *gin.Context, id uint) (sysAdmin []entity.SysAdmin)
	GetSysDeptList(c *gin.Context, DeptName string, DeptStatus int) (sysDept []entity.SysDept)
}
type ISysDeptServiceImpl struct {
}

func (s ISysDeptServiceImpl) GetSysDeptByName(c *gin.Context, deptName string) {
	result.Success(c, dao.GetSysDeptByName(deptName))
}
func (s ISysDeptServiceImpl) GetSysDeptById(c *gin.Context, id uint) {
	result.Success(c, dao.GetSysDeptById(id))
}
func (s ISysDeptServiceImpl) CreateSysDept(c *gin.Context, dept entity.SysDept) bool {
	if dao.CreateSysDept(dept) == true {
		result.Success(c, int(result.ApiCode.SUCCESS))
	} else {
		result.Failed(c, int(result.ApiCode.FAILED), "创建失败", nil)
	}
	return dao.CreateSysDept(dept)
}
func (s ISysDeptServiceImpl) DeleteSysDeptById(c *gin.Context, dto entity.SysDeptIdDto) bool {
	if dao.DeleteSysDeptById(dto) == true {
		result.Success(c, int(result.ApiCode.SUCCESS))
	} else {
		result.Failed(c, int(result.ApiCode.FAILED), "删除失败", nil)
	}
	return dao.DeleteSysDeptById(dto)
}
func (s ISysDeptServiceImpl) GetSysDeptSelectList(c *gin.Context) (sysDeptVo []entity.SysDeptVo) {
	result.Success(c, sysDeptVo)
	return sysDeptVo
}

func (s ISysDeptServiceImpl) UpdateSysDept(c *gin.Context, dept entity.SysDept) (sysDept entity.SysDept) {
	result.Success(c, dao.UpdateSysDept(dept))
	return sysDept
}
func (s ISysDeptServiceImpl) GetSysAdminByDeptId(c *gin.Context, id uint) (sysAdmin []entity.SysAdmin) {
	result.Success(c, dao.GetSysAdminByDeptId(id))
	return sysAdmin
}
func (s ISysDeptServiceImpl) GetSysDeptList(c *gin.Context, DeptName string, DeptStatus int) (sysDept []entity.SysDept) {
	result.Success(c, dao.GetSysDeptList(DeptName, strconv.Itoa(DeptStatus)))
	return sysDept
}

var SysDeptService ISysDeptService = &ISysDeptServiceImpl{}
