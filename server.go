package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/Sakib1994/gqlgen-social-media/graph"
	"github.com/Sakib1994/gqlgen-social-media/middleware"
	"github.com/go-chi/chi"
	"github.com/rs/cors"
	"github.com/vektah/gqlparser/v2/ast"

	"github.com/Sakib1994/gqlgen-social-media/db"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	dbConn := db.OpenDB("file:./social.db")
	defer dbConn.Close()
	queries := db.New(dbConn)

	// resolver := graph.NewResolver(queries)
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: graph.NewResolver(queries),
		Directives: graph.DirectiveRoot{
			Auth: func(ctx context.Context, obj interface{}, next graphql.Resolver) (interface{}, error) {
				if _, ok := ctx.Value(middleware.UserIDKey).(int64); !ok {
					log.Print("unauthorized")
					return nil, fmt.Errorf("unauthorized")
				}
				return next(ctx)
			},
		},
	}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})
	router := chi.NewRouter()

	// Add CORS middleware around every request
	// See https://github.com/rs/cors for full option listing
	router.Use(cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:8080", "http://localhost:5173"},
		AllowCredentials: true,
		Debug:            true,
		AllowedHeaders:   []string{"authorization", "content-type"},
	}).Handler)

	router.Handle("/", playground.Handler("GraphQL playground", "/query"))
	router.Handle("/query", middleware.AuthMiddleware(queries)(srv))

	log.Printf("connect to http://localhost:%s/ for GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
