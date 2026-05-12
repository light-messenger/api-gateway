package user

import pb "github.com/light-messenger/user-service/pkg/userservice"

type MutationResolver struct {
	client pb.UserServiceClient
}

func NewMutationResolver(client pb.UserServiceClient) *MutationResolver {
	return &MutationResolver{
		client: client,
	}
}
