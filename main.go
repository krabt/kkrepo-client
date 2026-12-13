package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/krabt/kkrepo-client/kkrepo"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	baseURL := os.Getenv("KKREPO_URL")
	admin := os.Getenv("KKREPO_ADMIN")
	password := os.Getenv("KKREPO_PASSWORD")
	if baseURL == "" || admin == "" || password == "" {
		return errors.New("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := kkrepo.NewClient(baseURL, kkrepo.WithBasicAuth(admin, password))
	stores, err := client.BlobStores.List(ctx)
	if err != nil {
		return fmt.Errorf("list blob stores: %w", err)
	}
	if len(stores.Stores) > 0 {
		for _, v := range stores.Stores {
			fmt.Printf("Blob Store: %s, Type: %s, Path: %s\n", v.Name, v.Type, v.Path)
		}
	}

	fmt.Printf("Blob Stores API reachable: %d stores returned\n", len(stores.Stores))
	return nil
}
