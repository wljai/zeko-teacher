package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"zeko-teacher/internal/config"
	"zeko-teacher/internal/handlers"
	"zeko-teacher/internal/middleware"
	"zeko-teacher/internal/services"
)

func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	app := gin.Default()
	authClient := services.NewAuthClient(cfg.AuthUrl)
	app.Use(middleware.CORS())
	app.Use(middleware.JWTAuth(authClient))

	classHandler := handlers.NewClassHandler(cfg, db, authClient)
	resourceHandler := handlers.NewResourceHandler(cfg, db, authClient)
	dictHandler := handlers.NewDictHandler(cfg, db)
	menuHandler := handlers.NewMenuHandler(cfg, db, authClient)
	api := app.Group("/zeko-teacher/api")
	{
		school := api.Group("/class")
		{
			school.GET("/list", classHandler.ClassList)
			school.POST("/add", classHandler.CreateClass)
			school.GET("/remove", classHandler.RemoveClass)
			school.POST("/update", classHandler.UpdateClass)
		}
		resource := api.Group("/resource")
		{
			resource.GET("/list", resourceHandler.ResourceList)
			resource.POST("/add", resourceHandler.CreateResource)
			resource.GET("/remove", resourceHandler.RemoveResource)
			resource.POST("/update", resourceHandler.UpdateResource)
		}
		dict := api.Group("/dict")
		{
			dict.GET("/dictListByType", dictHandler.DictByType)
		}
		//菜单管理
		menu := api.Group("/menu")
		{
			menu.GET("/tree", menuHandler.MenuTree)
		}
	}

	return app
}
