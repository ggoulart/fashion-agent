package mcp

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/clean"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	look struct {
		ID        int64       `json:"id" jsonschema:"number of the look"`
		Name      string      `json:"name"`
		Note      string      `json:"note"`
		Occasions []string    `json:"occasions"`
		Pieces    []lookPiece `json:"pieces"`
		Missing   []int64     `json:"missing_pieces" jsonschema:"numbers of the pieces of the look that left the closet; offer to replace them"`
		GoodTo    *int64      `json:"good_to" jsonschema:"lowest temperature, in °C, the look is good for; null if unknown"`
		Removed   bool        `json:"removed"`
		usage
	}
	lookPiece struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	lookChange struct {
		Before *look `json:"before,omitempty"`
		After  look  `json:"after"`
	}
	listLooksInput struct {
		Removed bool `json:"removed,omitempty" jsonschema:"true lists only the removed looks"`
	}
	lookList struct {
		Total int    `json:"total"`
		Looks []look `json:"looks"`
	}
	saveLookInput struct {
		Name      string   `json:"name" jsonschema:"short name, in Portuguese, for example: Jantar de inverno"`
		Pieces    []int64  `json:"pieces" jsonschema:"numbers of the pieces, from 2 to 12, in this order: coat, top, bottom, shoes and accessories; the site shows the first 4 on the cover"`
		Occasions []string `json:"occasions,omitempty" jsonschema:"occasions from list_categories"`
		Note      string   `json:"note,omitempty" jsonschema:"how to wear it, in Portuguese, for example: camisa por fora da calça"`
	}
	editLookInput struct {
		ID        int64    `json:"id" jsonschema:"number of the look"`
		Name      *string  `json:"name,omitempty"`
		Pieces    []int64  `json:"pieces,omitempty" jsonschema:"the full list, which replaces the current one, in the same order as save_look"`
		Occasions []string `json:"occasions,omitempty" jsonschema:"the full list, which replaces the current one"`
		Note      *string  `json:"note,omitempty" jsonschema:"empty text clears it"`
		Removed   *bool    `json:"removed,omitempty" jsonschema:"false brings back a removed look"`
	}
	lookRef struct {
		ID int64 `json:"id" jsonschema:"number of the look"`
	}
)

func addLookTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "list_looks", Title: "Listar looks", Annotations: readOnly,
		Description: "Lists the looks the person saved, with the pieces and the lowest temperature each one is good for. " + usageRule,
	}, answering(cfg, listLooks))

	sdk.AddTool(s, &sdk.Tool{
		Name: "save_look", Title: "Salvar look", Annotations: writes,
		Description: "Saves a look made of pieces in the closet, to appear on the site. Use it only when the person asks or agrees to save, after showing them the name and the pieces.",
	}, answering(cfg, saveLook))

	sdk.AddTool(s, &sdk.Tool{
		Name: "edit_look", Title: "Editar look", Annotations: writes,
		Description: "Changes a saved look. Send only the fields that change. undo does not work for looks: to go back, send the previous values again.",
	}, answering(cfg, editLook))

	sdk.AddTool(s, &sdk.Tool{
		Name: "remove_look", Title: "Remover look", Annotations: removes,
		Description: "Takes a look off the list; the pieces stay in the closet. Confirm first. edit_look can bring it back.",
	}, answering(cfg, func(ctx context.Context, v visit, in lookRef) (lookChange, error) {
		return changeLook(ctx, v, in.ID, domain.LookEdit{Removed: &yes})
	}))
}

func listLooks(ctx context.Context, v visit, in listLooksInput) (lookList, error) {
	all, err := v.Looks(ctx, in.Removed)
	out := lookList{Total: len(all), Looks: []look{}}
	for _, o := range all {
		out.Looks = append(out.Looks, toLook(o))
	}
	return out, err
}

func saveLook(ctx context.Context, v visit, in saveLookInput) (lookChange, error) {
	var c clean.Fields
	l := domain.Look{Name: c.Text(in.Name), Note: c.Text(in.Note), Occasions: c.Names(in.Occasions), Pieces: in.Pieces}
	if c.Err != nil {
		return lookChange{}, c.Err
	}
	o, err := v.SaveLook(ctx, l)
	return lookChange{After: toLook(o)}, err
}

func editLook(ctx context.Context, v visit, in editLookInput) (lookChange, error) {
	var c clean.Fields
	e := domain.LookEdit{Name: clean.IfSent(in.Name, c.Text), Note: clean.IfSent(in.Note, c.Text), Occasions: c.Names(in.Occasions), Pieces: in.Pieces, Removed: in.Removed}
	if c.Err != nil {
		return lookChange{}, c.Err
	}
	return changeLook(ctx, v, in.ID, e)
}

func changeLook(ctx context.Context, v visit, id int64, e domain.LookEdit) (lookChange, error) {
	before, after, err := v.EditLook(ctx, id, e)
	old := toLook(before)
	return lookChange{Before: &old, After: toLook(after)}, err
}

func toLook(o domain.Outfit) look {
	out := look{ID: o.ID, Name: o.Name, Note: o.Note, Occasions: append([]string{}, o.Occasions...), Pieces: []lookPiece{},
		Missing: append([]int64{}, o.Missing...), Removed: o.Removed, usage: usage(o.Usage)}
	for _, p := range o.Worn {
		out.Pieces = append(out.Pieces, lookPiece{p.ID, p.Name})
	}
	if o.Known {
		out.GoodTo = &o.GoodTo
	}
	return out
}
