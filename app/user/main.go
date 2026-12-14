package main

import (
	"log"
	"net"
	"os"

	"example.com/liveplatform/app/user/biz/model"
	"example.com/liveplatform/app/user/biz/repo"
	"example.com/liveplatform/app/user/biz/service"
	"example.com/liveplatform/kitex_gen/user/userservice"
	"example.com/liveplatform/pkg/database"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/pkg/transmeta"
	"github.com/cloudwego/kitex/server"
)

func main() {

	// 1. 读取数据库连接配置
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		log.Fatal("MYSQL_DSN is required")
	}

	// 2. 初始化 GORM
	db, err := database.NewMySQL(dsn)
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	defer sqlDB.Close()

	// 3. 初始化数据库表
	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatal(err)
	}

	// 4. 初始化 Repository
	repo := repo.NewUserRepository(db)

	// 5. 初始化业务 Service
	svc, err := service.NewUserService(repo)
	if err != nil {
		log.Fatal(err)
	}

	// 6. 初始化 Handler
	handler := &UserServiceImpl{
		svc: svc,
	}

	// 7. 配置监听地址
	addr, err := net.ResolveTCPAddr(
		"tcp",
		"127.0.0.1:9002",
	)
	if err != nil {
		log.Fatal(err)
	}

	// 8. 创建 Kitex Server
	svr := userservice.NewServer(
		handler,

		server.WithServiceAddr(addr),

		server.WithServerBasicInfo(
			&rpcinfo.EndpointBasicInfo{
				ServiceName: "liveplatform.user",
			},
		),

		server.WithMetaHandler(
			transmeta.ServerHTTP2Handler,
		),
	)

	// 9. 启动服务
	if err := svr.Run(); err != nil {
		log.Println(err)
	}
}
