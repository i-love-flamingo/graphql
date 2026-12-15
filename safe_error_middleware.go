package graphql

import (
	"context"
	"errors"

	"flamingo.me/flamingo/v3/framework/flamingo"
	gql "github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"flamingo.me/graphql/safe"
)

// GenericErrorMessage replaces the message of every resolver error that is not a safe.Error
const GenericErrorMessage = "general_error"

// SafeErrorMiddleware shows safe.Error resolver errors (full chain for safe.New, Safe() for safe.Expose); all others are logged and replaced with GenericErrorMessage.
type SafeErrorMiddleware struct {
	logger flamingo.Logger
}

// Inject dependencies
func (m *SafeErrorMiddleware) Inject(logger flamingo.Logger) *SafeErrorMiddleware {
	m.logger = logger.WithField(flamingo.LogKeyModule, "graphql").WithField(flamingo.LogKeyCategory, "safeErrors")

	return m
}

// Handle is the gqlgen OperationMiddleware
func (m *SafeErrorMiddleware) Handle(ctx context.Context, next gql.OperationHandler) gql.ResponseHandler {
	handler := next(ctx)

	return func(ctx context.Context) *gql.Response {
		resp := handler(ctx)
		if resp != nil {
			m.sanitize(ctx, resp.Errors)
		}

		return resp
	}
}

func (m *SafeErrorMiddleware) sanitize(ctx context.Context, errs gqlerror.List) {
	for _, gqlErr := range errs {
		if gqlErr == nil || len(gqlErr.Path) == 0 {
			continue
		}

		var safeErr safe.Error
		if gqlErr.Err != nil && errors.As(gqlErr.Err, &safeErr) {
			if safe.IsVerbatim(gqlErr.Err) {
				gqlErr.Message = gqlErr.Err.Error()
			} else {
				gqlErr.Message = safeErr.Safe()
			}

			continue
		}

		m.logger.WithContext(ctx).Error(gqlErr)

		gqlErr.Message = GenericErrorMessage
	}
}
