package main

import (
	"context"
	"fmt"
)

func showModels(ctx context.Context, home string) error {
	for _, name := range providerNames() {
		if err := showModelsOf(ctx, home, name); err != nil {
			fmt.Printf("%s: %v\n", name, err)
		}
	}
	return nil
}

func showModelsOf(ctx context.Context, home string, name providerName) error {
	provider, err := openProvider(home, name)
	if err != nil {
		return err
	}
	models, err := provider.Models(ctx)
	for _, model := range models {
		fmt.Printf("%s/%s\n", name, model)
	}
	return err
}
