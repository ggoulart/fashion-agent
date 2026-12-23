package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const LocalAccount = "local@localhost"

type visit struct {
	*usecase.Closet
	who string
}

// visiting is the only way the tools reach a closet: the login chooses it, and
// nothing Claude sends can choose another.
func visiting[In, Out any](cfg Config, run func(context.Context, visit, In) (*sdk.CallToolResult, Out, error)) sdk.ToolHandlerFor[In, Out] {
	return func(ctx context.Context, req *sdk.CallToolRequest, in In) (*sdk.CallToolResult, Out, error) {
		var none Out
		who := account(req)
		closet, err := cfg.Closets.Of(ctx, who)
		if errors.Is(err, domain.ErrNoCloset) {
			return nil, none, fmt.Errorf("%w (%s)", err, who)
		} else if err != nil {
			return nil, none, publicError(cfg.Logger, err)
		}
		result, out, err := run(ctx, visit{closet, who}, in)
		if err != nil {
			return nil, none, publicError(cfg.Logger, err)
		}
		return result, out, nil
	}
}

func answering[In, Out any](cfg Config, run func(context.Context, visit, In) (Out, error)) sdk.ToolHandlerFor[In, Out] {
	return visiting(cfg, func(ctx context.Context, v visit, in In) (*sdk.CallToolResult, Out, error) {
		out, err := run(ctx, v, in)
		return nil, out, err
	})
}

func account(req *sdk.CallToolRequest) string {
	if req.Extra != nil && req.Extra.TokenInfo != nil {
		if email, _ := req.Extra.TokenInfo.Extra["email"].(string); email != "" {
			return email
		}
	}
	return LocalAccount
}

func publicError(log *slog.Logger, err error) error {
	var known domain.UserError
	if errors.As(err, &known) {
		return known
	}
	log.Error("storage failed", "err", err)
	return errors.New("não foi possível acessar o closet")
}
