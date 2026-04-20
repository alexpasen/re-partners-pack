package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"re-partners-test/internal/api"
	"re-partners-test/internal/app"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

func main() {

	application := app.NewApp()

	httpApi := api.NewAPI(api.Config{App: application})

	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		lambda.Start(httpadapter.NewV2(httpApi.Http()).ProxyWithContext)
	} else {
		server := api.NewServer(httpApi.Http())
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM|syscall.SIGQUIT, syscall.SIGKILL)
		defer cancel()

		if err := server.Run(ctx); err != nil {
			slog.Default().Error("server stopped", "error", err)
		}
	}
}
