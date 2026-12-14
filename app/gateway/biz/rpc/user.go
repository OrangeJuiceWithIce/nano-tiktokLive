package rpc

import (
	"time"

	"example.com/liveplatform/kitex_gen/user/userservice"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/pkg/transmeta"
	"github.com/cloudwego/kitex/transport"
)

var UserClient userservice.Client

func InitUserClient() error {

	cli, err := userservice.NewClient(
		"liveplatform.user",

		client.WithHostPorts(
			"127.0.0.1:9002",
		),

		client.WithTransportProtocol(
			transport.GRPC,
		),

		client.WithRPCTimeout(
			3*time.Second,
		),

		client.WithClientBasicInfo(
			&rpcinfo.EndpointBasicInfo{
				ServiceName: "liveplatform.gateway",
			},
		),

		client.WithMetaHandler(
			transmeta.ClientHTTP2Handler,
		),
	)

	if err != nil {
		return err
	}

	UserClient = cli

	return nil
}
