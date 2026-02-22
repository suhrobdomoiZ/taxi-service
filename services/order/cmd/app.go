package cmd

import (
	"context"
	"log/slog"
	"os"
)

func main() {
	ctx := context.Background()

	a, err := app.New(ctx) //поднимаем
	if err != nil {
		slog.Error("cmd.main: %w", err)

		os.Exit(1)
	}

	if err := a.Run(); err != nil { //запускаем
		slog.Error("cmd.main: %w", err)

		os.Exit(1)
	}
}
