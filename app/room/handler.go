package main

import (
	"context"
	"fmt"

	room "example.com/liveplatform/kitex_gen/room"
)

// RoomServiceImpl implements the last service interface defined in the IDL.
type RoomServiceImpl struct{}

// GetRoom implements the RoomServiceImpl interface.
func (s *RoomServiceImpl) GetRoom(ctx context.Context, req *room.GetRoomRequest) (resp *room.GetRoomResponse, err error) {
	if req.GetRoomId() <= 0 {
		return nil, fmt.Errorf("invalid room id")
	}

	resp = &room.GetRoomResponse{
		RoomId:   req.GetRoomId(),
		AnchorId: 10001,
		Title:    "我的第一个直播间",
		Status:   room.RoomStatus_ROOM_STATUS_LIVING,
	}

	return resp, nil
}
