package result

type Codes struct {
	SUCCESS                                 uint
	FAILED                                  uint
	Message                                 map[uint]string
	NOAUTH                                  uint
	AUTHFORMATERROR                         uint
	INVALIDTOKEN                            uint
	MissingLoginParameter                   uint
	VerificationCodeHasExpired              uint
	CAPTCHANOTTRUE                          uint
	PASSWORDNOTTRUE                         uint
	STATUSISENABLE                          uint
	ROLENAMEALREADYEXISTS                   uint
	DELSYSMENUFAILED                        uint
	MENUISEXIST                             uint
	MissingChangePasswordParameter          uint
	RESETPASSWORD                           uint
	MissingModificationOfPersonalParameters uint
	MissingNewAdminParameter                uint
	USERNAMEALREADYEXISTS                   uint
	POSTALREADYEXISTS                       uint
	FILEUPLOADERROR                         uint
}

var ApiCode = &Codes{
	SUCCESS:                                 200,
	FAILED:                                  501,
	Message:                                 map[uint]string{},
	NOAUTH:                                  403,
	AUTHFORMATERROR:                         405,
	INVALIDTOKEN:                            406,
	MissingLoginParameter:                   407,
	VerificationCodeHasExpired:              408,
	CAPTCHANOTTRUE:                          409,
	PASSWORDNOTTRUE:                         410,
	STATUSISENABLE:                          411,
	ROLENAMEALREADYEXISTS:                   412,
	DELSYSMENUFAILED:                        413,
	MENUISEXIST:                             414,
	MissingChangePasswordParameter:          415,
	RESETPASSWORD:                           416,
	MissingModificationOfPersonalParameters: 417,
	MissingNewAdminParameter:                418,
	USERNAMEALREADYEXISTS:                   419,
	POSTALREADYEXISTS:                       420,
	FILEUPLOADERROR:                         421,
}

func init() {
	ApiCode.Message = map[uint]string{
		ApiCode.SUCCESS:                                 "成功",
		ApiCode.FAILED:                                  "失败",
		ApiCode.NOAUTH:                                  "header请求头为空",
		ApiCode.AUTHFORMATERROR:                         "header请求头格式错误",
		ApiCode.INVALIDTOKEN:                            "无效的Token或者登录过期,请重新登录！",
		ApiCode.MissingLoginParameter:                   "缺少登录参数",
		ApiCode.VerificationCodeHasExpired:              "验证码已失效",
		ApiCode.CAPTCHANOTTRUE:                          "验证码不正确，请重新输入",
		ApiCode.PASSWORDNOTTRUE:                         "密码不正确",
		ApiCode.STATUSISENABLE:                          "您的账号已被停用,请联系管理员",
		ApiCode.ROLENAMEALREADYEXISTS:                   "角色名称或权限字符已存在，请重新输入",
		ApiCode.DELSYSMENUFAILED:                        "删除菜单失败",
		ApiCode.MENUISEXIST:                             "菜单已存在",
		ApiCode.MissingChangePasswordParameter:          "缺少修改密码参数",
		ApiCode.RESETPASSWORD:                           "修改密码成功",
		ApiCode.MissingModificationOfPersonalParameters: "缺少修改个人信息参数",
		ApiCode.MissingNewAdminParameter:                "缺少添加管理员参数",
		ApiCode.USERNAMEALREADYEXISTS:                   "用户名已存在",
		ApiCode.POSTALREADYEXISTS:                       "岗位已存在",
		ApiCode.FILEUPLOADERROR:                         "文件上传失败",
	}
}
func (c *Codes) GetMessage(code uint) string {
	message, ok := c.Message[code]
	if !ok {
		return "未知错误"
	}
	return message
}
