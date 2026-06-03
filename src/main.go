package main

import (
	"charity-material-service/src/database"
	"charity-material-service/src/routers"
	"charity-material-service/src/seed"
	"fmt"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	dbPath := "./data/charity.db"
	if err := os.MkdirAll("./data", 0755); err != nil {
		fmt.Printf("创建数据目录失败: %v\n", err)
		return
	}

	db := database.InitDB(dbPath)
	defer db.Close()

	database.RunMigrations(db)

	if len(os.Args) > 1 && os.Args[1] == "--seed" {
		fmt.Println("开始导入种子数据...")
		seed.SeedAll(db)
		fmt.Println("种子数据导入完成!")
		return
	}

	if len(os.Args) > 1 && os.Args[1] == "--reset-seed" {
		fmt.Println("重置并导入种子数据...")
		database.ClearAllTables(db)
		seed.SeedAll(db)
		fmt.Println("种子数据重置完成!")
		return
	}

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	routers.SetupRoutes(e, db)

	port := ":8080"
	fmt.Printf("服务启动在端口 %s\n", port)
	fmt.Println("API文档请查看 README.md")
	e.Logger.Fatal(e.Start(port))
}
