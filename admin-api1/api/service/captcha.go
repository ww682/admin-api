package service

import (
	"admin-api/common/util"
	"github.com/mojocn/base64Captcha"
	"image/color"
)

var store = util.RedisStore{}

//生成验证码
func CaptMake() (id, b64s string) {
	var driver base64Captcha.Driver
	var driverString base64Captcha.DriverString
	captchaConfig := base64Captcha.DriverString{
		Height:          40,
		Width:           200,
		NoiseCount:      3,                                      //干扰点数量
		ShowLineOptions: 2 | 1,                                  //干扰线样式。1: 竖线 2: 横线 4: 点 8: 混淆曲线
		Length:          6,                                      //验证码长度
		Source:          "1234567890qwertyuiopasdfghjklzxcvbnm", //字符集
		BgColor: &color.RGBA{
			R: 3,
			G: 102,
			B: 214,
			A: 125,
		},
		Fonts: []string{"wqy-microhei.ttc"},
	}
	driverString = captchaConfig
	driver = driverString.ConvertFonts()
	captcha := base64Captcha.NewCaptcha(driver, &store)
	lid, lb64s, _, _ := captcha.Generate()
	return lid, lb64s
}

//验证验证码
func CaptVerify(id, answer string) bool {
	if store.Verify(id, answer, false) {
		return true
	} else {
		return false
	}
}
