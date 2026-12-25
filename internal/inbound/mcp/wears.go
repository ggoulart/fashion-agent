package mcp

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	usage struct {
		Days int64  `json:"days_worn" jsonschema:"on how many days wearing it was recorded"`
		Last string `json:"last_worn" jsonschema:"last day recorded, like 2026-12-24; empty if there is none"`
	}
	woreInput struct {
		Day    string  `json:"day" jsonschema:"the date the person wore it, like 2026-12-24"`
		Look   int64   `json:"look,omitempty" jsonschema:"number of the saved look, if it was one"`
		Pieces []int64 `json:"pieces,omitempty" jsonschema:"numbers of the pieces worn; may be left out if the look was worn as it is. If something was swapped, send the full list of what was worn"`
	}
	wore struct {
		Day    string      `json:"day"`
		Look   int64       `json:"look,omitempty"`
		Pieces []lookPiece `json:"pieces"`
	}
	wearRef struct {
		Day    string  `json:"day" jsonschema:"the date of the wrong record, like 2026-12-24"`
		Pieces []int64 `json:"pieces" jsonschema:"numbers of the pieces that were not worn that day"`
	}
)

const usageRule = `days_worn and last_worn come from what the person told you: 0 means no record, not never worn. When suggesting, avoid repeating what they wore in the last few days.`

func addWearTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "record_wear", Title: "Registrar uso", Annotations: writes,
		Description: "Records what the person wore on a day: a saved look, separate pieces, or a look with swaps. Use it when they tell you what they wore, not when you only suggested it. " +
			"If you are unsure about the piece or the day, ask first. Repeating the same day does not count twice.",
	}, answering(cfg, recordWear))

	sdk.AddTool(s, &sdk.Tool{
		Name: "remove_wear", Title: "Remover uso", Annotations: removes,
		Description: "Deletes a wear recorded by mistake. The pieces and looks do not change. undo does not work here: to go back, record it again.",
	}, answering(cfg, func(ctx context.Context, v visit, in wearRef) (wearRef, error) {
		return in, v.DidNotWear(ctx, in.Day, in.Pieces)
	}))
}

func recordWear(ctx context.Context, v visit, in woreInput) (wore, error) {
	out := wore{Day: in.Day, Look: in.Look, Pieces: []lookPiece{}}
	worn, err := v.Wore(ctx, domain.Wear(in))
	for _, p := range worn {
		out.Pieces = append(out.Pieces, lookPiece{p.ID, p.Name})
	}
	return out, err
}
