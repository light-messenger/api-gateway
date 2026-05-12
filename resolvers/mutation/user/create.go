package user

import (
	"context"
	"strconv"

	"github.com/graph-gophers/graphql-go"
	pb "github.com/light-messenger/user-service/pkg/userservice"
)

type CreateArgs struct {
	Input CreateInput
}

type CreateInput struct {
	Nickname string
	Password string
}

func (r *MutationResolver) Create(ctx context.Context, args CreateArgs) (graphql.ID, error) {
	resp, err := r.client.Create(ctx, &pb.CreateRequest{
		Nickname: args.Input.Nickname,
		Password: args.Input.Password,
	})
	if err != nil {
		return "", err
	}

	return graphql.ID(strconv.FormatInt(resp.GetId(), 10)), nil
}
