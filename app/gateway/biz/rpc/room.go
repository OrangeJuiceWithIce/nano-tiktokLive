package rpc

import (
	"time"

	"example.com/liveplatform/kitex_gen/room/roomservice"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/transmeta"
	"github.com/cloudwego/kitex/transport"
)

var RoomClient roomservice.Client

func InitRoomClient() error {

	cli, err := roomservice.NewClient(
		"liveplatform.room",

		client.WithMetaHandler(transmeta.ClientHTTP2Handler),

		client.WithHostPorts("127.0.0.1:9001"),

		client.WithTransportProtocol(transport.GRPC),

		client.WithRPCTimeout(2*time.Second),
	)

	if err != nil {
		return err
	}

	RoomClient = cli

	return nil
}
