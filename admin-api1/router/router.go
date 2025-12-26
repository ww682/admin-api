package router

import (
	"admin-api/api/controller"
	"admin-api/common/config"
	"admin-api/middleware"
	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Cors())
	r.StaticFS("/uploads", gin.Dir(config.Config.ImageSettings.UploadDir, true))
	r.Use(middleware.Logger())

	register(r)
	return r
}
func register(r *gin.Engine) {
	// 公共接口（无需鉴权）
	r.GET("/api/captcha", controller.Captcha)                            // 获取验证码
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler)) // Swagger文档
	api := r.Group("/api", middleware.LogMiddleware())
	{
		api.POST("/login", controller.Login) // 用户登录
	}
	// JWT鉴权接口组（需登录验证）
	jwt := r.Group("/api", middleware.AuthMiddleware())
	{
		// 岗位管理
		jwt.POST("/post/add", controller.CreateSysPost)                 // 添加岗位
		jwt.GET("/post/list", controller.GetSysPostList)                // 获取岗位列表
		jwt.GET("/post/info", controller.GetSysPostById)                // 根据ID获取岗位信息
		jwt.PUT("/post/update", controller.UpdateSysPost)               // 更新岗位
		jwt.DELETE("/post/delete", controller.DeleteSysPostById)        // 删除岗位
		jwt.DELETE("/post/batch/delete", controller.BatchDeleteSysPost) // 批量删除岗位
		jwt.PUT("/post/updateStatus", controller.UpdateSysPostStatus)   // 更新岗位状态
		jwt.GET("/post/vo/list", controller.QuerySysPostVoList)         // 岗位下拉列表

		// 部门管理
		jwt.GET("/dept/list", controller.GetSysDeptList)          // 获取部门列表
		jwt.POST("/dept/add", controller.CreateSysDept)           // 添加部门
		jwt.GET("/dept/info", controller.GetSysDeptById)          // 获取部门详情
		jwt.PUT("/dept/update", controller.UpdateSysDept)         // 更新部门
		jwt.DELETE("/dept/delete", controller.DeleteSysDeptById)  // 删除部门
		jwt.GET("/dept/vo/list", controller.GetSysDeptSelectList) // 获取部门下拉列表

		// 菜单管理
		jwt.POST("/menu/add", controller.CreateSysMenu)          // 添加菜单
		jwt.GET("/menu/vo/list", controller.QuerySysMenuVoList)  // 获取菜单VO列表
		jwt.GET("/menu/info", controller.GetSysMenu)             // 获取菜单详情
		jwt.PUT("/menu/update", controller.UpdateSysMenu)        // 更新菜单
		jwt.DELETE("/menu/delete", controller.DeleteSysRoleMenu) // 删除菜单
		jwt.GET("/menu/list", controller.GetSysMenuList)         // 获取菜单列表

		// 角色管理
		jwt.POST("/role/add", controller.CreateSysRole)                  // 添加角色
		jwt.GET("/role/info", controller.GetSysRoleById)                 // 获取角色详情
		jwt.PUT("/role/update", controller.UpdateSysRole)                // 更新角色
		jwt.DELETE("/role/delete", controller.DeleteSysRoleById)         // 删除角色
		jwt.PUT("/role/updateStatus", controller.UpdateSysRoleStatus)    // 更新角色状态
		jwt.GET("/role/list", controller.GetSysRoleList)                 // 获取角色列表
		jwt.GET("/role/vo/list", controller.GetSysRoleSelectList)        // 获取角色下拉列表
		jwt.GET("/role/vo/idList", controller.GetSysRoleMenuList)        // 获取角色菜单ID列表
		jwt.PUT("/role/assignPermissions", controller.AssignPremessions) // 角色分配权限

		// 管理员管理
		jwt.POST("/admin/add", controller.CreateSysAdmin)                           // 添加管理员
		jwt.GET("/admin/info", controller.GetSysAdminInfo)                          // 获取管理员信息
		jwt.PUT("/admin/update", controller.UpdateSysAdmin)                         // 更新管理员
		jwt.DELETE("/admin/delete", controller.DeleteSysAdminById)                  // 删除管理员
		jwt.PUT("/admin/updateStatus", controller.UpdateSysAdminStatus)             // 更新管理员状态
		jwt.PUT("/admin/updatePassword", controller.ResetSysAdminPassword)          // 重置管理员密码
		jwt.GET("/admin/list", controller.GetSysAdminList)                          // 获取管理员列表
		jwt.PUT("/admin/updatePersonal", controller.UpdatePersonal)                 // 更新个人信息
		jwt.PUT("/admin/updatePersonalPassword", controller.UpdatePersonalPassword) // 更新个人密码

		// 文件上传
		jwt.POST("/upload", controller.Upload) // 文件上传

		jwt.GET("/sysLoginInfo/list", controller.GetSysLoginInfoList)
		jwt.DELETE("/sysLoginInfo/batch/delete", controller.BatchDeleteSysLoginInfo)
		jwt.DELETE("/sysLoginInfo/delete", controller.DeleteSysLoginInfoById)
		jwt.DELETE("/sysLoginInfo/clean", controller.CleanSysLoginInfo)

		//操作日志
		jwt.GET("/sysOperationLog/list", controller.GetSysOperationLogList)
		jwt.DELETE("/sysOperationLog/delete", controller.DeleteSysOperationLogById)
		jwt.DELETE("/sysOperationLog/batch/delete", controller.BatchDeleteSysOperationLog)
		jwt.DELETE("/sysOperationLog/clean", controller.CleanSysOperationLog)
	}
}
