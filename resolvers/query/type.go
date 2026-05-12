package query

import (
	"github.com/light-messenger/api-gateway/resolvers/query/user"
)

type QueryResolver struct {
	userResolver *user.QueryResolver
}

func NewResolver(userResolver *user.QueryResolver) *QueryResolver {
	return &QueryResolver{
		userResolver: userResolver,
	}
}

func (r *QueryResolver) UserQuery() *user.QueryResolver {
	return r.userResolver
}
