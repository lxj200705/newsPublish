package models

import (
	// "database/sql"
	// "fmt"
	"time"

	"github.com/astaxie/beego/orm"
	// "github.com/astaxie/beego"
	_ "github.com/go-sql-driver/mysql"
)

// func init() {
// 	// 操作数据库代码
// 	// "用户名：密码@[连接方式](主机名：端口号)/数据库名"
// 	db, err := sql.Open("mysql", "root:123456@tcp(127.0.0.1:3306)/data?charset=utf8mb4&parseTime=True&loc=Local")
// 	if err != nil {
// 		beego.Info("Open error:", err)
// 		beego.Error("Open error:", err)
// 		fmt.Println("Open error:", err)
// 		return
// 	}
// 	// 关闭数据库
// 	defer db.Close()
// 	// 创建表
// 	// _, err = db.Exec("create table user(name VARCHAR(40),password VARCHAR(40));")
// 	// if err != nil {
// 	// 	beego.Info("创建表失败:", err)
// 	// 	beego.Error("创建表失败:", err)
// 	// 	fmt.Println("创建表失败:", err)
// 	// 	return
// 	// }
// 	// 增删改查
// 	// db.Exec("insert into user(name,password) values(?,?)", "chuanzhi", "heima")
// 	// 查询
// 	res, err := db.Query("select name from user")
// 	if err != nil {
// 		beego.Info("Query error:", err)
// 		beego.Error("Query error:", err)
// 		fmt.Println("Query error:", err)
// 	}
// 	var name string
// 	for res.Next() {
// 		res.Scan(&name)
// 		beego.Info(name)
// 	}
// }
/*
 Model中放的是表的设计
*/
// 定义一个结构体
type User struct {
	Id       int
	Name     string
	Password string
	Articles []*Article `orm:"reverse(many)"`
}
type Article struct {
	Id       int       `orm:"pk;auto;"`
	ArtiName string    `orm:"size(20)"`
	Artime   time.Time `orm:"auto_now"`
	Acount   int       `orm:"default(0);null"`
	Acontent string    `orm:"size(500)"`
	Aimg     string    `orm:"size(100)"`
	// rel(fk)正向设置
	ArticleType *ArticleType `orm:"rel(fk)"`
	Users       []*User      `orm:"rel(m2m)"`
}
type ArticleType struct {
	Id       int
	TypeName string `orm:"size(20)"`
	// reverse(many)反向设置 成对存在
	Article []*Article `orm:"reverse(many)"`
}

func init() {
	// ORm操作数据库
	// 获取数据库链接对象
	orm.RegisterDataBase("default", "mysql", "root:123456@tcp(127.0.0.1:3306)/data?charset=utf8mb4&parseTime=True&loc=Local")
	// 创建表
	// 注册表
	orm.RegisterModel(new(User), new(Article), new(ArticleType))
	// 生成表  第一个参数数据库别名 第二个参数是否强制更新 第三个参数过程是否可见
	orm.RunSyncdb("default", false, true)
	// 操作表 在controller 中操作
	//

}
