package graph

import (
	"context"
	"fmt"

	"github.com/MamangRust/pointofsalegraphql/pkg/logger"
	"go.uber.org/zap"
)

type ResolverFunction[T any] func(ctx context.Context) (T, error)

type resolverHandler struct {
	logger logger.LoggerInterface
}

func NewResolverHandler(logger logger.LoggerInterface) *resolverHandler {
	return &resolverHandler{
		logger: logger,
	}
}

func ResolverHandle[T any](h *resolverHandler, method string, ctx context.Context, fn ResolverFunction[T]) (T, error) {
	var zero T

	result, err := fn(ctx)
	if err != nil {
		h.handleResolverError(err, method)
		return zero, err
	}

	h.logger.Info(fmt.Sprintf("Resolver %s completed successfully", method))
	return result, nil
}

func (h *resolverHandler) handleResolverError(err error, method string) {
	h.logger.Error(
		fmt.Sprintf("Resolver error in %s", method),
		zap.Error(err),
	)
}
