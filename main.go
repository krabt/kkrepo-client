package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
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
	// insecure, err := parseInsecureEnv(baseURL, os.Getenv("KKREPO_INSECURE"))
	// if err != nil {
	// 	return err
	// }
	return runWithConfig(
		baseURL,
		os.Getenv("KKREPO_ADMIN"),
		os.Getenv("KKREPO_PASSWORD"),
		false,
		os.Stdout,
	)
}

func runWithConfig(baseURL, admin, password string, insecure bool, output io.Writer) error {
	if baseURL == "" || admin == "" || password == "" {
		return errors.New("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	options := []kkrepo.Option{kkrepo.WithBasicAuth(admin, password)}
	if insecure {
		options = append(options, kkrepo.WithInsecureSkipVerify())
	}
	client := kkrepo.NewClient(baseURL, options...)
	stores, err := client.BlobStores.List(ctx)
	if err != nil {
		return fmt.Errorf("list blob stores: %w", err)
	}
	if len(stores.Stores) > 0 {
		for _, v := range stores.Stores {
			if _, err := fmt.Fprintf(output, "Blob Store: %s, Type: %s, Path: %s\n", v.Name, v.Type, v.Path); err != nil {
				return fmt.Errorf("write blob store output: %w", err)
			}
		}
	}

	if _, err := fmt.Fprintf(output, "Blob Stores API reachable: %d stores returned\n", len(stores.Stores)); err != nil {
		return fmt.Errorf("write blob store summary: %w", err)
	}
	return nil
}

func parseInsecureEnv(baseURL, value string) (bool, error) {
	parsedURL, err := url.Parse(baseURL)
	if err != nil || !strings.EqualFold(parsedURL.Scheme, "https") {
		return false, nil
	}
	if value == "" {
		return false, nil
	}
	insecure, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("KKREPO_INSECURE must be a boolean value: %w", err)
	}
	return insecure, nil
}
