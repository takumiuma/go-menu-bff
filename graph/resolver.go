package graph

//go:generate go run github.com/99designs/gqlgen generate

// This file will not be regenerated automatically.
//
// リゾルバの依存性を定義します。

import "go-menu-bff/internal/client"

// Resolver はGraphQLリゾルバで使用する依存性を保持します
type Resolver struct {
	MenuClient *client.MenuClient
}

// NewResolver は新しいResolverを作成します
func NewResolver(menuClient *client.MenuClient) *Resolver {
	return &Resolver{
		MenuClient: menuClient,
	}
}
