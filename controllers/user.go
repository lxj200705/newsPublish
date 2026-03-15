package controllers

import (
	"mybeegodemo/models"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/orm"
)

type UserController struct {
	beego.Controller // 继承自beego的控制器
}

func (this *UserController) ShowRegister() {
	this.TplName = "register.html"
}

func (this *UserController) HandlerPost() {
	// 1.获取数据
	userName := this.GetString("userName")
	password := this.GetString("password")
	// beego.Info(userName, password)
	// 2.校验数据
	if userName == "" || password == "" {
		this.Data["errmsg"] = "返回数据不完整，请重新注册"
		beego.Info("返 回数据不完整，请重新注册")
		this.TplName = "register.html"
		return
	}
	// 3.操作数据
	// 3.1 获取orm对象
	o := orm.NewOrm()
	var user models.User
	user.Name = userName
	user.Password = password
	// 3.2 插入数据库
	o.Insert(&user)
	// 4.返回页面
	// this.Ctx.WriteString("注册成功")
	// 返回浏览器一个状态码，请求成功了，你需要在发起一个/login请求，不能使用this.Data传递数据
	this.Redirect("/login", 302)
	// 虽然返回的是登录页面，但是地址没有改变，说明没有重定向到登录页面，不会重新请求，直接返回页面，可以使用this.Data传递数据，只是传递空白页面。如果返回页面函数有逻辑处理，这里不能生效
	// this.TplName = "login.html"
}

/*
状态码

1xx 100 请求发送成功，但是需要继续发送
2xx 200 请求成功
3xx 300 302 资源被转移，重定向
4xx 404 请求错误，请求的资源不存在
5xx 500 服务器错误
*/
func (this *UserController) ShowLogin() {
	userName := this.Ctx.GetCookie("userName")
	if userName != "" {
		this.Data["userName"] = userName
		this.Data["checked"] = "checked"
	} else {
		this.Data["userName"] = ""
		this.Data["checked"] = ""

	}
	this.TplName = "login.html"

}
func (this *UserController) HandlerLogin() {
	// 1.获取数据
	userName := this.GetString("userName")
	password := this.GetString("password")
	// beego.Info(userName, password)
	// 2.校验数据
	if userName == "" || password == "" {
		this.Data["errmsg"] = "登录数据不完整"
		this.TplName = "login.html"
		return
	}
	// 3.操作数据
	// 3.1 获取orm对象
	o := orm.NewOrm()
	var user models.User
	user.Name = userName
	err := o.Read(&user, "name")
	if err != nil {
		this.Data["errmsg"] = "用户不存在"
		this.TplName = "login.html"
		return
	}
	if user.Password != password {
		this.Data["errmsg"] = "密码错误"
		this.TplName = "login.html"
		return
	}
	// 4.返回页面
	data := this.GetString("remember")
	// this.Ctx.WriteString("登录成功")
	if data == "on" {
		this.Ctx.SetCookie("userName", userName, 100)
	} else {
		// 删除cookie
		this.Ctx.SetCookie("userName", userName, -1)
	}
	this.SetSession("userName", userName)
	this.Redirect("/article/showArticleList", 302)
}
func (this *UserController) Logout() {

	// 退出登录
	// 删除session
	this.DelSession("userName")
	// 跳转到登录页面
	this.Redirect("/login", 302)
}
