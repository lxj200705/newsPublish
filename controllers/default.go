package controllers

import (
	model "mybeegodemo/models"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/orm"
)

type MainController struct {
	beego.Controller // 继承自beego的控制器
}

// get请求默认请求到get方法，post请求默认到post请求
func (c *MainController) Get() {
	c.Data["Website"] = "beego.me" // 传递数据给试图
	c.Data["Email"] = "astaxie@gmail.com"
	c.Data["data"] = "china"
	c.TplName = "register.html" // 指定试图文件
}

func (c *MainController) Post() {
	c.Data["data"] = "lxj"
	c.TplName = "register.html" // 指定试图文件
}

func (c *MainController) ShowGet() {
	// 获取ORM对象 不存在开启和关闭数据库
	o := orm.NewOrm()
	// 执行某个操作函数 增删改查
	/*
		// 插入
		var user models.Hello
		user.Name = "lxj"
		user.Password = "zj"
		// 插入操作 返回的是插入了多少条
		count, err := o.Insert(&user)
		if err != nil {
			beego.Error("插入数据失败", err)
		}
		beego.Info(count)
	*/
	/*
		// 查询操作
		var user models.Hello
		user.Id = 1
		// Id是主键的话可以布写，默认查询
		err := o.Read(&user, "Id")
		if err != nil {
			beego.Error("查询失败", err)
		}
		// 返回结果
		beego.Info(user)
	*/
	/*
		// 更新操作
		var user models.Hello
		user.Id = 1
		err := o.Read(&user)
		if err != nil {
			beego.Error("要更新的数据不存在", err)
		}
		user.Name = "zj"
		count, err := o.Update(&user)
		if err != nil {
			beego.Error("更新失败", err)
		}
		beego.Info(count)
	*/
	// 删除操作
	var user model.User
	user.Id = 1
	// 如果不查询直接删除，删除对象的主键要有值
	count, err := o.Delete(&user)
	if err != nil {
		beego.Error("删除失败", err)
	}
	beego.Info(count)
	c.Data["data"] = "lxj"
	c.TplName = "login.html" // 指定试图文件
}
