package main

import (
	"context"
	"fmt"
	"log"

	"github.com/satoshi0ta/entdemo/ent"
	"github.com/satoshi0ta/entdemo/ent/user"

	_ "github.com/lib/pq"
)

func main() {
	client, err := ent.Open("postgres", "host=localhost port=5432 user=postgres dbname=demo password=password sslmode=disable")
	if err != nil {
		log.Fatalf("failed opening connection to postgres: %v", err)
	}
	defer client.Close()
	// バージョン管理されたマイグレーションを使用するため、自動マイグレーションは無効化
	// マイグレーションは以下のコマンドで適用してください：
	// atlas migrate apply --dir "file://ent/migrate/migrations" --url "postgres://postgres:password@localhost:5432/demo?search_path=public&sslmode=disable"

	// Create a user
	_, err = CreateUser(context.Background(), client)
	if err != nil {
		log.Fatalf("failed creating user: %v", err)
	}

	// Query the user
	_, err = QueryUser(context.Background(), client)
	if err != nil {
		log.Fatalf("failed querying user: %v", err)
	}
}

func CreateUser(ctx context.Context, client *ent.Client) (*ent.User, error) {
	u, err := client.User.
		Create().
		SetAge(30).
		SetName("a8m").
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed creating user: %w", err)
	}
	log.Println("user was created: ", u)
	return u, nil
}

func QueryUser(ctx context.Context, client *ent.Client) (*ent.User, error) {
	u, err := client.User.
		Query().
		Where(user.Name("a8m")).
		// `Only` fails if no user found,
		// or more than 1 user returned.
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed querying user: %w", err)
	}
	log.Println("user returned: ", u)
	return u, nil
}
