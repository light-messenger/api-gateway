package main

import (
	"log"
	"net/http"

	"github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
	"github.com/light-messenger/api-gateway/internal/client"
	mutationResolver "github.com/light-messenger/api-gateway/resolvers/mutation"
	userMutation "github.com/light-messenger/api-gateway/resolvers/mutation/user"
	queryResolver "github.com/light-messenger/api-gateway/resolvers/query"
	userQuery "github.com/light-messenger/api-gateway/resolvers/query/user"
	"github.com/light-messenger/api-gateway/schema"
)

type RootResolver struct {
	*queryResolver.QueryResolver
	*mutationResolver.MutationResolver
}

func main() {
	conn, err := client.NewClient("localhost:6666")
	if err != nil {
		log.Fatalf("grpc connect error: %v", err)
	}
	defer conn.Close()

	userClient := client.NewUserServiceClient(conn)

	schemaString, err := schema.Load()
	if err != nil {
		log.Fatalf("schema load error: %v", err)
	}

	userQueryResolver := userQuery.NewQueryResolver(userClient)
	userMutationResolver := userMutation.NewMutationResolver(userClient)

	rootResolver := &RootResolver{
		QueryResolver:    queryResolver.NewResolver(userQueryResolver),
		MutationResolver: mutationResolver.NewResolver(userMutationResolver),
	}

	gqlSchema := graphql.MustParseSchema(
		schemaString,
		rootResolver,
	)

	handler := &relay.Handler{
		Schema: gqlSchema,
	}

	http.Handle("/query", handler)
	log.Println("api-gateway on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
