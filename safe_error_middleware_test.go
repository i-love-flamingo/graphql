package graphql_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"flamingo.me/flamingo/v3/framework/flamingo"
	gql "github.com/99designs/gqlgen/graphql"
	"github.com/stretchr/testify/assert"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"flamingo.me/graphql"
	"flamingo.me/graphql/safe"
)

var errItemNotFound = safe.New("item not found")

func TestSafeErrorMiddleware_Handle(t *testing.T) {
	t.Parallel()

	path := ast.Path{ast.PathName("Commerce_Cart")}

	tests := []struct {
		name            string
		err             *gqlerror.Error
		expectedMessage string
		expectedExt     map[string]any
	}{
		{
			name:            "safe error keeps message and extensions",
			err:             &gqlerror.Error{Message: "voucher expired", Path: path, Err: safe.New("voucher expired"), Extensions: map[string]any{"code": "verbatim_voucher_error"}},
			expectedMessage: "voucher expired",
			expectedExt:     map[string]any{"code": "verbatim_voucher_error"},
		},
		{
			name:            "wrapped verbatim sentinel keeps full chain text",
			err:             &gqlerror.Error{Message: "x", Path: path, Err: fmt.Errorf("item not found for itemID %q: %w", "x", errItemNotFound)},
			expectedMessage: "item not found for itemID \"x\": item not found",
		},
		{
			name:            "explicit expose returns only msg",
			err:             &gqlerror.Error{Message: "ctx: magento 400: rule 17 failed", Path: path, Err: fmt.Errorf("ctx: %w", safe.Expose(errors.New("magento 400: rule 17 failed"), "voucher_not_applicable"))},
			expectedMessage: "voucher_not_applicable",
		},
		{
			name:            "unsafe prefix around verbatim sentinel is part of the client message",
			err:             &gqlerror.Error{Message: "x", Path: path, Err: fmt.Errorf("db at 10.0.0.1 failed: %w", errItemNotFound)},
			expectedMessage: "db at 10.0.0.1 failed: item not found",
		},
		{
			name:            "expose around verbatim sentinel returns exposed msg",
			err:             &gqlerror.Error{Message: "x", Path: path, Err: safe.Expose(fmt.Errorf("ctx: %w", errItemNotFound), "cart_outdated")},
			expectedMessage: "cart_outdated",
		},
		{
			name:            "unsafe error is sanitized",
			err:             &gqlerror.Error{Message: "dial tcp 10.0.0.1: refused", Path: path, Err: errors.New("dial tcp 10.0.0.1: refused"), Extensions: map[string]any{"code": "x"}},
			expectedMessage: graphql.GenericErrorMessage,
			expectedExt:     map[string]any{"code": "x"},
		},
		{
			name:            "resolver gqlerror without Err is sanitized",
			err:             &gqlerror.Error{Message: "internal detail", Path: path},
			expectedMessage: graphql.GenericErrorMessage,
		},
		{
			name:            "validation error without path is kept",
			err:             &gqlerror.Error{Message: "Cannot query field \"foo\""},
			expectedMessage: "Cannot query field \"foo\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := new(graphql.SafeErrorMiddleware).Inject(flamingo.NullLogger{})
			next := func(_ context.Context) gql.ResponseHandler {
				return func(_ context.Context) *gql.Response {
					return &gql.Response{Errors: gqlerror.List{tt.err}}
				}
			}

			resp := m.Handle(t.Context(), next)(t.Context())

			assert.Equal(t, tt.expectedMessage, resp.Errors[0].Message)
			assert.Equal(t, tt.expectedExt, resp.Errors[0].Extensions)
		})
	}
}
