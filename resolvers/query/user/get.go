package user

import (
	"context"
	"strconv"
	"time"

	"github.com/graph-gophers/graphql-go"
	pb "github.com/light-messenger/user-service/pkg/userservice"
)

type GetArgs struct {
	Input GetInput
}

type GetInput struct {
	ID graphql.ID
}

type User struct {
	id           int64
	nickname     string
	registeredAt time.Time
}

func (u *User) ID() graphql.ID {
	return graphql.ID(strconv.FormatInt(u.id, 10))
}

func (u *User) Nickname() string {
	return u.nickname
}

func (u *User) RegisteredAt() graphql.Time {
	return graphql.Time{Time: u.registeredAt}
}

func (r *QueryResolver) Get(ctx context.Context, args GetArgs) (*User, error) {
	id, err := strconv.ParseInt(string(args.Input.ID), 10, 64)
	if err != nil {
		return nil, err
	}

	resp, err := r.client.Get(ctx, &pb.GetRequest{Id: id})
	if err != nil {
		return nil, err
	}

	return &User{
		id:           resp.GetUser().GetId(),
		nickname:     resp.GetUser().GetNickname(),
		registeredAt: resp.GetUser().GetRegisteredAt().AsTime(),
	}, nil
}
