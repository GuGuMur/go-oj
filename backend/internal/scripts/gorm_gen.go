package main

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gen"
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

func main() {
	// 连接数据库
	db, err := gorm.Open(sqlite.Open("data/users.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	// 自动迁移
	db.AutoMigrate(&User{})

	// 初始化生成器
	g := gen.NewGenerator(gen.Config{
		OutPath: "internal/dal/query",
		Mode:    gen.WithDefaultQuery,
	})

	// 关联数据库
	g.UseDB(db)

	// 生成所有模型代码
	g.ApplyBasic(User{})

	// 执行生成
	g.Execute()
}
