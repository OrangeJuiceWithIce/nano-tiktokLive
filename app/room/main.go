package main

import (
	"log"
	"net"

	"example.com/liveplatform/kitex_gen/room/roomservice"
	"github.com/cloudwego/kitex/pkg/transmeta"
	"github.com/cloudwego/kitex/server"
)

func main() {
	addr, err := net.ResolveTCPAddr("tcp", "127.0.0.1:9001")
	if err != nil {
		log.Fatal(err)
	}

	svr := roomservice.NewServer(
		&RoomServiceImpl{},
		server.WithServiceAddr(addr),
		server.WithMetaHandler(transmeta.ServerHTTP2Handler),
	)

	if err := svr.Run(); err != nil {
		log.Fatal(err)
	}
}
