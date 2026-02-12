package main

import (
	"LadderCompetitionPlatform/app"
	"LadderCompetitionPlatform/config"
	"LadderCompetitionPlatform/models"
	"LadderCompetitionPlatform/utils"

	"github.com/gin-gonic/gin"
)

func Init(router *gin.Engine) {
	config.ConfigInit()       // 初始化配置文件
	models.DBConnectionInit() // 初始化数据库连接
	utils.LoggerInit()        // 初始化日志

	app.BeforeRequestAppInit(router) // beforeRequest.go
	app.LoginAppInit(router)         // login.go 登录与注册
	app.UserAppInit(router)          // 处理用户信息的增删改查
	app.DataAppInit(router)          // 处理用户上传的数据集
	app.ModelAppInit(router)         // 处理包括算法等的数据集
	app.TrainAppInit(router)         // 处理 /train 请求，负责校验数据并使用Docker容器启动模型进行判题。
	app.CompetitionAppInit(router)   // 管理员发布比赛、修改比赛等
	app.RecordAppInit(router)        // 查询比赛记录
	app.StaticAppInit(router)        // 处理文件下载请求
	app.DocsInit(router)             // Swagger/Knife4j 的配置入口,自动生成在线接口文档,前端开发人员需要看的
	app.IThingsCompatAppInit(router) // 兼容 ithings-new 前端联调用的最小 API 集
}

// @title Ladder Competition Platform
// @version 1.0
// @description ↑ ↑ ↓ ↓ ← → ← → B A
// @termsOfService  http://swagger.io/terms/

// @contact.name Ruizhe Ma
// @contact.email ruizhe_ma@tju.edu.cn

// @host 127.0.0.1:8000
// @BasePath /
func main() {
	router := gin.Default()                                           // 创建一个默认的 Gin 路由器实例
	Init(router)                                                      // 调用上面的 Init 函数，完成配置加载和路由注册
	router.Run(config.Config.App.Host + ":" + config.Config.App.Port) // 监听并在 0.0.0.0:8002 (根据配置文件) 上启动服务
}
