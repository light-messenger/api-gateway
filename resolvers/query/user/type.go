package user

import pb "github.com/light-messenger/user-service/pkg/userservice"

type QueryResolver struct {
	client pb.UserServiceClient
}

func NewQueryResolver(client pb.UserServiceClient) *QueryResolver {
	return &QueryResolver{
		client: client,
	}
}
