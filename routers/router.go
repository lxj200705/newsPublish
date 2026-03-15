package routers

import (
	"mybeegodemo/controllers"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context"
)

func init() {
	beego.InsertFilter("/article/*", beego.BeforeExec, Filfter)
	beego.Router("/", &controllers.MainController{}, "get:ShowGet;post:Post")
	// beego.Router("/", &controllers.MainController{})
	// 给请求指定自定义方法 一个请求指定一个方法
	// beego.Router("/login", &controllers.MainController{}, "get:ShowLogin;post:PostFunc")
	// 给多个请求指定一个方法
	// beego.Router("/index", &controllers.IndexController{}, "get,post:HandleFunc")
	// // 给所有请求指定一个方法
	// beego.Router("/login", &controllers.LoginController{}, "*:HandleFunc")
	// // 当两种指定方法冲突的时候 范围越小优先级越高
	// beego.Router("/login", &controllers.LoginController{}, "*:HandleFunc;post:PostFunc")
	// 添加注册路由
	beego.Router("/register", &controllers.UserController{}, "get:ShowRegister;post:HandlerPost")
	beego.Router("/login", &controllers.UserController{}, "get:ShowLogin;post:HandlerLogin")
	// 文章列表页访问
	beego.Router("/article/showArticleList", &controllers.ArticleController{}, "get:ShowArticleList")
	// 添加文章

	beego.Router("/article/addArticle", &controllers.ArticleController{}, "get:ShowAddArticle;post:HandleAddArticle")
	beego.Router("/article/showArticleDetail", &controllers.ArticleController{}, "get:ShowArticleDetail")
	beego.Router("/article/updateArticle", &controllers.ArticleController{}, "get:ShowUpdateArticle;post:HandleUpdateArticle")
	beego.Router("/article/deleteArticle", &controllers.ArticleController{}, "get:DeleteArticle")
	// 添加分类
	beego.Router("/article/addType", &controllers.ArticleController{}, "get:ShowAddType;post:HandelAddType")
	// 退出登录
	beego.Router("/article/logout", &controllers.UserController{}, "get:Logout")

}

// 过滤器函数
var Filfter = func(ctx *context.Context) {
	userName := ctx.Input.Session("userName")
	if userName == nil {
		ctx.Redirect(302, "/login")
	}
}
