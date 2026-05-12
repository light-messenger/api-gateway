package client

import (
	pb "github.com/light-messenger/user-service/pkg/userservice"
	"google.golang.org/grpc"
)

func NewUserServiceClient(conn *grpc.ClientConn) pb.UserServiceClient {
	return pb.NewUserServiceClient(conn)
}
