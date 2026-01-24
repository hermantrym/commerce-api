package main

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/hermantrym/commerce-api/config"
	"github.com/hermantrym/commerce-api/graph"
	"github.com/hermantrym/commerce-api/graph/generated"
	"github.com/hermantrym/commerce-api/internal/auth"
	"github.com/hermantrym/commerce-api/internal/repository"
	"github.com/hermantrym/commerce-api/internal/service"
	"github.com/hermantrym/commerce-api/pkg/database"
)

func main() {
	// Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize Database (Inject DSN from Config)
	db := database.Connect(cfg.DatabaseURL)

	// Wiring Repository Layer
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Wiring Service Layer
	authService := service.NewAuthService(userRepo)
	catalogService := service.NewCatalogService(productRepo, categoryRepo)
	cartService := service.NewCartService(cartRepo)
	transactionService := service.NewTransactionService(orderRepo, cartRepo)

	// Setup GraphQL Schema
	es := generated.NewExecutableSchema(generated.Config{
		Resolvers: &graph.Resolver{
			AuthService:        authService,
			CatalogService:     catalogService,
			CartService:        cartService,
			TransactionService: transactionService,
		},
	})

	srv := handler.New(es)
	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.Options{})

	// Define Routes with Middleware
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))

	// Middleware Auth
	authMiddleware := auth.Middleware(userRepo)
	http.Handle("/query", authMiddleware(srv))

	// Start Server using Port from Config
	log.Printf("🚀 Server is ready! Go to http://localhost:%s/ for GraphQL playground", cfg.AppPort)
	log.Fatal(http.ListenAndServe(":"+cfg.AppPort, nil))
}
