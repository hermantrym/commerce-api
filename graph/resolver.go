package graph

import "github.com/hermantrym/commerce-api/internal/service"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	AuthService        service.AuthService
	CatalogService     service.CatalogService
	CartService        service.CartService
	TransactionService service.TransactionService
}
