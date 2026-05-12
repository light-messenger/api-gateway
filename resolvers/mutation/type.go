package mutation

import "github.com/light-messenger/api-gateway/resolvers/mutation/user"

type MutationResolver struct {
	userResolver *user.MutationResolver
}

func NewResolver(userResolver *user.MutationResolver) *MutationResolver {
	return &MutationResolver{
		userResolver: userResolver,
	}
}

func (r *MutationResolver) UserMutation() *user.MutationResolver {
	return r.userResolver
}
