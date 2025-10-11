package main

import (
	"fmt"

	"github.com/MamangRust/pointofsalegraphql/internal/app"
	"go.uber.org/zap"
)

func main() {
	server, err := app.NewServer()
	if err != nil {
		server.Logger.Error("Failed to initialize server",
			zap.String("stage", "initialization"),
			zap.Error(err),
		)
		panic(fmt.Sprintf("❌ Server initialization failed: %v", err))
	}

	if err := server.Run(); err != nil {
		server.Logger.Fatal("Server stopped unexpectedly",
			zap.String("stage", "runtime"),
			zap.Error(err),
		)
	}

	server.Logger.Info("🛑 Server gracefully stopped")
}
