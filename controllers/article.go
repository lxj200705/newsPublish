package controllers

import (
	"math"
	"mybeegodemo/models"
	"path"
	"time"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/orm"
)

type ArticleController struct {
	beego.Controller
}

/*
 流程四步走：请求-》路由-》控制器-》试图（MVC）
 业务四步骤：获取数据-》校验数据-》数据处理-》返回视图
*/
// 展示文章列表页
func (this *ArticleController) ShowArticleList() {
	// seesion判断
	userName := this.GetSession("userName")
	if userName == nil {
		this.Redirect("/login", 302)
	}
	// 高级查询
	// 1.指定表
	o := orm.NewOrm()
	qs := o.QueryTable("Article") // queryseter
	var article []models.Article
	typename := this.GetString("select")
	pageIndex, err := this.GetInt("pageIndex")
	// 获取总页数
	pageSize := 2
	start := (pageIndex - 1) * pageSize
	// _, err := qs.All(&article)
	// if err != nil {
	// 	beego.Error("查询数据错误")
	// 	return
	// }
	var count int64
	// 查询总记录数
	if typename == "" {
		count, _ = qs.Count()
	} else {
		count, _ = qs.Limit(pageSize, start).RelatedSel("ArticleType").Filter("ArticleType__TypeName", typename).Count()
	}
	/*
	 天花板函数：两个浮点数相除，得到一个浮点数，向上取整
	 地板函数：两个浮点数相除，得到一个浮点数，向下取整
	*/
	pageCount := int(math.Ceil(float64(count) / float64(pageSize)))
	// 获取页码

	if err != nil {
		pageIndex = 1
	}

	// beego.Info(pageIndex)
	// 获取数据库部分数据 第一个参数，获取几条数据,第二个参数从那条数据开始获取，返回值还是说querySeter

	// 获取文章类型
	var types []models.ArticleType
	o.QueryTable("ArticleType").All(&types)
	// 根据选中的类型，查询相应的类型文章

	if typename == "" {
		qs.Limit(pageSize, start).RelatedSel("ArticleType").All(&article)
	} else {
		qs.Limit(pageSize, start).RelatedSel("ArticleType").Filter("ArticleType__TypeName", typename).All(&article)
	}

	// 传递数据
	this.Data["typeName"] = typename
	this.Data["pageIndex"] = pageIndex
	this.Data["pageCount"] = pageCount
	this.Data["count"] = count
	this.Data["articles"] = article
	this.Data["types"] = types
	// 指定视图布局
	this.Layout = "layout.html"
	this.TplName = "index.html"
}

// 查看页面详情
func (this *ArticleController) ShowArticleDetail() {
	// 获取数据
	id, err := this.GetInt("articleId")
	if err != nil {
		beego.Info("传递的链接错误")
	}
	o := orm.NewOrm()
	var article models.Article
	article.Id = id
	// o.Read(&article)
	o.QueryTable("Article").RelatedSel("ArticleType").Filter("Id", id).One(&article)

	// 修改阅读量
	article.Acount += 1
	o.Update(&article)
	// 多对多插入浏览记录
	m2m := o.QueryM2M(&article, "Users")
	userName := this.GetSession("userName")
	if userName == nil {
		this.Redirect("/login", 302)
		return
	}
	var user models.User
	user.Name = userName.(string)
	o.Read(&user, "Name")
	m2m.Add(user)
	// 多对多查询
	var users []models.User
	// o.LoadRelated(&article, "Users")
	o.QueryTable("User").Filter("Articles__Article__Id", id).Distinct().All(&users)
	// 返回视图页面
	this.Data["users"] = users
	this.Data["article"] = article
	userLayout := this.GetSession("userName")
	this.Data["userName"] = userLayout
	this.Layout = "layout.html"
	this.TplName = "content.html"
}

// 展示添加文章页面
func (this *ArticleController) ShowAddArticle() {
	// 查询所有类型数据并展示
	o := orm.NewOrm()
	var articleTypes []models.ArticleType
	o.QueryTable("ArticleType").All(&articleTypes)
	this.Data["types"] = articleTypes
	this.TplName = "add.html"
}

// 获取添加文章数据
func (this *ArticleController) HandleAddArticle() {
	// 获取数据
	articleName := this.GetString("articleName")
	content := this.GetString("content")
	// 校验数据
	if articleName == "" || content == "" {
		this.Data["errmsg"] = "添加数据不完整"
		this.TplName = "add.html"
		return
	}
	// beego.Info(articleName, content)
	// 处理文件上传 file 文件的字节流,hand文件头，里面有文件的名称和大小 err 错误信息
	file, hand, err := this.GetFile("uploadname")
	defer file.Close()
	if err != nil {
		this.Data["errmsg"] = "文件上传失败"
		this.TplName = "add.html"
		return
	}
	// 第一个参数，前端页面的name字段 第二个参数 是路径加文件名称 特别注意，路径前面需要加一个 .
	// this.SaveToFile("uploadname", "./static/img"+hand.Filename)
	// 上传文件需要考虑的
	// 1.文件大小
	if hand.Size > 500000000 {
		this.Data["errmsg"] = "文件太大,请重新上传"
		this.TplName = "add.html"
		return
	}
	// 2.文件格式 path.Ext() 获取文件后缀名
	ext := path.Ext(hand.Filename)
	if ext != ".jpg" && ext != ".png" && ext != ".jpeg" {
		this.Data["errmsg"] = "文件格式出错误,请重新上传"

		this.TplName = "add.html"
		return
	}
	// 3.防止重名
	fileName := time.Now().Format("2006-01-02 15_04_05") + ext
	// beego.Info(fileName)
	// 存储
	this.SaveToFile("uploadname", "./static/img/"+fileName)
	// this.SaveToFile("uploadname", "./static/img/"+fileName)

	// 处理数据
	// 插入操作
	o := orm.NewOrm()
	var article models.Article
	article.ArtiName = articleName
	article.Acontent = content
	// 取的时候不需要 加  .
	article.Aimg = "/static/img/" + fileName
	// 给文章添加类型
	typeName := this.GetString("select")
	// 根据名称查询对象
	var articleType models.ArticleType
	articleType.TypeName = typeName
	o.Read(&articleType, "TypeName")
	article.ArticleType = &articleType
	o.Insert(&article)
	// 返回页面
	this.Redirect("/article/showArticleList", 302)
}

// 显示编辑页面
func (this *ArticleController) ShowUpdateArticle() {
	// 获取数据
	id, err := this.GetInt("articleId")
	if err != nil {
		beego.Error("获取数据失败", err)
		// this.TplName = "add.html"
		return
	}
	// 校验数据
	// 查询相应文章
	o := orm.NewOrm()
	var article models.Article
	article.Id = id
	o.Read(&article)
	// 数据处理
	// 返回视图
	this.Data["article"] = article
	this.TplName = "update.html"
}

// 封装上传文件函数
func UploadFile(this *beego.Controller, filePath string) string {
	// beego.Info(articleName, content)
	// 处理文件上传 file 文件的字节流,hand文件头，里面有文件的名称和大小 err 错误信息
	file, hand, err := this.GetFile(filePath)
	if hand.Filename == "" {
		return "NoImg"
	}
	if err != nil {
		this.Data["errmsg"] = "文件上传失败"
		this.TplName = "add.html"
		return ""
	}
	defer file.Close()
	// 第一个参数，前端页面的name字段 第二个参数 是路径加文件名称 特别注意，路径前面需要加一个 .
	// this.SaveToFile("uploadname", "./static/img"+hand.Filename)
	// 上传文件需要考虑的
	// 1.文件大小
	if hand.Size > 500000000 {
		this.Data["errmsg"] = "文件太大,请重新上传"
		this.TplName = "add.html"
		return ""
	}
	// 2.文件格式 path.Ext() 获取文件后缀名
	ext := path.Ext(hand.Filename)
	if ext != ".jpg" && ext != ".png" && ext != ".jpeg" {
		this.Data["errmsg"] = "文件格式出错误,请重新上传"

		this.TplName = "add.html"
		return ""
	}
	// 3.防止重名
	fileName := time.Now().Format("2006-01-02 15_04_05") + ext
	// beego.Info(fileName)
	// 存储
	this.SaveToFile(filePath, "./static/img/"+fileName)
	return "/static/img/" + fileName
}

// 处理编辑页面数据
func (this *ArticleController) HandleUpdateArticle() {
	// 获取数据
	id, err := this.GetInt("articleId")
	articleName := this.GetString("articleName")
	content := this.GetString("content")
	// file, hand, err := this.GetString("uploadname")
	filePath := UploadFile(&this.Controller, "uploadname")
	// 数据校验
	if err != nil || articleName == "" || content == "" || filePath == "" {
		beego.Error("请求错误")
		return
	}
	// 数据处理
	o := orm.NewOrm()
	var article models.Article
	article.Id = id
	err = o.Read(&article)
	if err != nil {
		beego.Error("更新的文章不存在")
		return
	}
	article.ArtiName = articleName
	article.Acontent = content
	if filePath != "NoImg" {
		article.Aimg = filePath
	}

	o.Update(&article)
	// 返回视图
	this.Redirect("/article/showArticleList", 302)
}

// 删除文章处理
func (this *ArticleController) DeleteArticle() {
	// 获取数据
	id, err := this.GetInt("articleId")
	if err != nil {
		beego.Error("删除文章请求路径错误")
		return
	}
	// 校验数据
	// 数据处理
	// 删除操作
	o := orm.NewOrm()
	var article models.Article
	article.Id = id
	o.Delete(&article)
	// 返回视图
	this.Redirect("/article/showArticleList", 302)

}

// 展示添加类型页面
func (this *ArticleController) ShowAddType() {
	o := orm.NewOrm()
	var articleTypes []models.ArticleType
	o.QueryTable("ArticleType").All(&articleTypes)
	// 传递数据
	this.Data["types"] = articleTypes
	this.TplName = "addType.html"
}

// 处理添加类型数据
func (this *ArticleController) HandelAddType() {
	// 获取数据
	typeName := this.GetString("typeName")
	// 校验数据
	if typeName == "" {
		beego.Info("信息传递不完整，请重新输入")
		return
	}
	// 处理数据
	o := orm.NewOrm()
	var articleType models.ArticleType
	articleType.TypeName = typeName
	o.Insert(&articleType)
	// 返回视图
	// 只返回页面，不会渲染数据，也就是不会执行ShowAddType
	// this.TplName = "addType.html"
	this.Redirect("/article/addType", 302)

}
