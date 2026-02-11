package main

import (
	"log"
	"os"
	"path/filepath"

	"backend/internal/config"
	"backend/internal/db"
	"backend/internal/models"

	"go.uber.org/mock/mockgen/model"
	"gorm.io/gen"
	// "backend/internal/routes"
)

func main() {
	cfg := config.Load()
	ensureDir(filepath.Dir(cfg.DBPath))

	database, err := db.InitSQLite(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	g := gen.NewGenerator(gen.Config{
		OutPath: "../backend/dal/query",
		/* Mode: gen.WithoutContext|gen.WithDefaultQuery*/
		//if you want the nullable field generation property to be pointer type, set FieldNullable true
		/* FieldNullable: true,*/
		//if you want to generate index tags from database, set FieldWithIndexTag true
		/* FieldWithIndexTag: true,*/
		//if you want to generate type tags from database, set FieldWithTypeTag true
		/* FieldWithTypeTag: true,*/
		//if you need unit tests for query code, set WithUnitTest true
		/* WithUnitTest: true, */
	})
	g.UseDB(database)

	// apply basic crud api on structs or table models which is specified by table name with function
	// GenerateModel/GenerateModelAs. And generator will generate table models' code when calling Excute.
	g.ApplyBasic(models.User{}, models.Post{}, models.PostThumb{}, models.PostFavour{}, models.Question{}, models.QuestionSubmit{})

	// apply diy interfaces on structs or table models
	g.ApplyInterface(func(method model.Method) {}, models.User{}, models.Post{}, models.PostThumb{}, models.PostFavour{}, models.Question{}, models.QuestionSubmit{})

	// execute the action of code generation
	g.Execute()

	// router := routes.Register(database, cfg)
	// if err := router.Run(":" + cfg.Port); err != nil {
	// 	log.Fatalf("server failed: %v", err)
	// }
	println(database)
}

func ensureDir(dir string) {
	if dir == "." || dir == "" {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
}
