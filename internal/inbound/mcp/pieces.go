package mcp

import (
	"context"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	piece struct {
		ID         int64             `json:"id" jsonschema:"the number of the piece, which the person sees on the site"`
		Name       string            `json:"name"`
		Type       string            `json:"type"`
		Colors     []string          `json:"colors"`
		Weathers   []string          `json:"weathers"`
		Occasions  []string          `json:"occasions"`
		Brand      string            `json:"brand"`
		Doubt      string            `json:"doubt" jsonschema:"a question still open about the piece"`
		Link       string            `json:"link" jsonschema:"address of the piece at the shop"`
		LinkText   string            `json:"link_text" jsonschema:"text of the link, such as the name of the product at the shop"`
		PriceCents int64             `json:"price_cents" jsonschema:"price in euro cents: 4300 is €43.00; 0 if unknown"`
		Layer      int64             `json:"layer" jsonschema:"1 on the skin, 2 in the middle, 3 on the outside; 0 if unknown"`
		Warmth     int64             `json:"warmth" jsonschema:"how many °C the piece warms beyond a T-shirt; 0 if unknown"`
		Details    map[string]string `json:"details" jsonschema:"product details from the shop, in Portuguese, for example Material: 100% algodão"`
		Official   bool              `json:"official_photo" jsonschema:"true if the first photo is the shop's"`
		Photos     []string          `json:"photos" jsonschema:"photo_id of each photo"`
		Removed    bool              `json:"removed"`
	}
	change struct {
		ID     int64  `json:"change_id"`
		When   string `json:"when"`
		Who    string `json:"who"`
		Action string `json:"action" jsonschema:"adicionou (added), editou (edited), removeu (removed) or desfez (undid)"`
		Before *piece `json:"before,omitempty"`
		After  piece  `json:"after"`
	}
	listInput struct {
		Text     string `json:"text,omitempty" jsonschema:"words in any field; all of them must appear"`
		Type     string `json:"type,omitempty"`
		Color    string `json:"color,omitempty"`
		Weather  string `json:"weather,omitempty" jsonschema:"calor, meia estação or frio"`
		Occasion string `json:"occasion,omitempty"`
		Removed  bool   `json:"removed,omitempty" jsonschema:"true lists only the removed pieces"`
	}
	listedPiece struct {
		piece
		usage
	}
	pieceList struct {
		Total  int           `json:"total"`
		Tshirt int64         `json:"tshirt_temperature" jsonschema:"lowest temperature, in °C, at which the person is fine in just a T-shirt; 0 if unknown"`
		Pieces []listedPiece `json:"pieces"`
	}
	addInput struct {
		Name       string            `json:"name" jsonschema:"short name of the piece, in Portuguese, for example: Calça jeans reta"`
		Type       string            `json:"type" jsonschema:"one of the types in list_categories"`
		Colors     []string          `json:"colors,omitempty" jsonschema:"colors from list_categories, one per item, the main one first"`
		Weathers   []string          `json:"weathers,omitempty" jsonschema:"weathers from list_categories"`
		Occasions  []string          `json:"occasions,omitempty" jsonschema:"occasions from list_categories"`
		Brand      string            `json:"brand,omitempty" jsonschema:"one of the brands in list_categories"`
		Doubt      string            `json:"doubt,omitempty" jsonschema:"a question left open, in Portuguese; empty if there is none"`
		Link       string            `json:"link,omitempty" jsonschema:"full address of the piece at the shop, with https://"`
		LinkText   string            `json:"link_text,omitempty" jsonschema:"name of the product at the shop, without the price"`
		PriceCents int64             `json:"price_cents,omitempty" jsonschema:"current price in euro cents: 4300 is €43.00"`
		Layer      int64             `json:"layer,omitempty" jsonschema:"1 on the skin, 2 in the middle, 3 on the outside"`
		Warmth     int64             `json:"warmth,omitempty" jsonschema:"how many °C the piece warms beyond a T-shirt, from 1 to 30"`
		Details    map[string]string `json:"details,omitempty" jsonschema:"product details from the shop, in Portuguese, for example Material: 100% algodão"`
		Official   bool              `json:"official_photo,omitempty" jsonschema:"true if the first photo is the shop's"`
		Photos     []string          `json:"photos,omitempty" jsonschema:"photo_id of the photos already sent"`
	}
	editInput struct {
		ID           int64             `json:"id" jsonschema:"number of the piece"`
		Name         *string           `json:"name,omitempty"`
		Type         *string           `json:"type,omitempty"`
		Colors       []string          `json:"colors,omitempty" jsonschema:"the full list, which replaces the current one; one color per item, the main one first"`
		Weathers     []string          `json:"weathers,omitempty" jsonschema:"the full list, which replaces the current one"`
		Occasions    []string          `json:"occasions,omitempty" jsonschema:"the full list, which replaces the current one"`
		Brand        *string           `json:"brand,omitempty"`
		Doubt        *string           `json:"doubt,omitempty" jsonschema:"empty text once the question is settled"`
		Link         *string           `json:"link,omitempty" jsonschema:"full address of the piece at the shop, with https://; empty also clears link_text"`
		LinkText     *string           `json:"link_text,omitempty" jsonschema:"name of the product at the shop, without the price"`
		PriceCents   *int64            `json:"price_cents,omitempty" jsonschema:"current price in euro cents: 4300 is €43.00; 0 clears it"`
		Layer        *int64            `json:"layer,omitempty" jsonschema:"1 on the skin, 2 in the middle, 3 on the outside; 0 clears it"`
		Warmth       *int64            `json:"warmth,omitempty" jsonschema:"how many °C the piece warms beyond a T-shirt, from 1 to 30; 0 clears it"`
		Details      map[string]string `json:"details,omitempty" jsonschema:"only the details that change; empty text clears one"`
		Official     *bool             `json:"official_photo,omitempty" jsonschema:"true if the first photo is the shop's"`
		AddPhotos    []string          `json:"add_photos,omitempty" jsonschema:"photo_id to add"`
		RemovePhotos []string          `json:"remove_photos,omitempty" jsonschema:"photo_id to take off the piece"`
	}
	pieceRef struct {
		ID int64 `json:"id" jsonschema:"number of the piece"`
	}
	historyInput struct {
		ID    int64 `json:"id,omitempty" jsonschema:"number of the piece; without it, shows all"`
		Limit int   `json:"limit,omitempty" jsonschema:"how many changes to show, up to 100; 20 by default"`
	}
	history struct {
		Changes []change `json:"changes"`
	}
	tshirtTemp struct {
		Degrees int64 `json:"degrees" jsonschema:"lowest temperature, in °C, at which the person is fine in just a T-shirt"`
	}
	changeRef struct {
		ID int64 `json:"change_id"`
	}
)

const dressingRule = `To choose clothes for a temperature, add up the warmth of the pieces on the upper body: the combination is good down to tshirt_temperature minus that sum.
Use at most one piece per layer: 1 on the skin, 2 in the middle, 3 on the outside. Example: someone fine in just a T-shirt at 22 °C, with a fleece of 5 and a coat of 9, is fine down to 8 °C.
It is an estimate: wind and rain need more. A value of 0 means unknown; if coats lack it, say so and offer to suggest one.`

const warmthRule = `Fill in layer and warmth only for pieces on the upper body that warm more than a T-shirt: suggest a value by comparing with pieces that already have one, and confirm with the person. If they say they were cold or hot, suggest the adjustment.`

func addPieceTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "list_pieces", Title: "Listar peças", Annotations: readOnly,
		Description: "Lists the pieces in the closet. The filters are optional and ignore accents and case. " + dressingRule + "\n" + usageRule,
	}, answering(cfg, listPieces))

	sdk.AddTool(s, &sdk.Tool{
		Name: "add_piece", Title: "Adicionar peça", Annotations: writes,
		Description: "Adds a new piece, with the names from list_categories. Use it after the person confirms the classification. " + warmthRule,
	}, answering(cfg, addPiece))

	sdk.AddTool(s, &sdk.Tool{
		Name: "edit_piece", Title: "Editar peça", Annotations: writes,
		Description: "Changes a piece. Send only the fields that change; an empty text or list clears the field. Type, brand, colors, weathers and occasions must be in list_categories. " + warmthRule,
	}, answering(cfg, editPiece))

	sdk.AddTool(s, &sdk.Tool{
		Name: "remove_piece", Title: "Remover peça", Annotations: removes,
		Description: "Takes a piece out of the closet. undo brings it back.",
	}, answering(cfg, removePiece))

	sdk.AddTool(s, &sdk.Tool{
		Name: "history", Title: "Ver histórico", Annotations: readOnly,
		Description: "Shows the latest changes, newest first, with the change_id that undo takes.",
	}, answering(cfg, showHistory))

	sdk.AddTool(s, &sdk.Tool{
		Name: "undo", Title: "Desfazer mudança", Annotations: writes,
		Description: "Undoes a change (a removal too), if the piece has not changed since.",
	}, answering(cfg, undoChange))

	sdk.AddTool(s, &sdk.Tool{
		Name: "set_tshirt_temperature", Title: "Ajustar temperatura só de camiseta", Annotations: writes,
		Description: "Changes the lowest temperature at which the person is fine in just a T-shirt, the starting point for the warmth sum. Use it when they tell you that number.",
	}, answering(cfg, func(ctx context.Context, v visit, in tshirtTemp) (tshirtTemp, error) {
		return in, cfg.Closets.SetTshirtTemp(ctx, v.Slug, in.Degrees)
	}))
}

func listPieces(ctx context.Context, v visit, in listInput) (pieceList, error) {
	found, err := v.Search(ctx, domain.Filter(in))
	if err != nil {
		return pieceList{}, err
	}
	used, err := v.Usages(ctx)
	out := pieceList{Total: len(found), Tshirt: v.TshirtTemp, Pieces: []listedPiece{}}
	for _, p := range found {
		out.Pieces = append(out.Pieces, listedPiece{piece(p), usage(used.Pieces[p.ID])})
	}
	return out, err
}

func addPiece(ctx context.Context, v visit, in addInput) (change, error) {
	p, err := in.piece()
	if err != nil {
		return change{}, err
	}
	c, err := v.Add(ctx, v.who, p)
	return toChange(c), err
}

func editPiece(ctx context.Context, v visit, in editInput) (change, error) {
	e, err := in.edit()
	if err != nil {
		return change{}, err
	}
	c, err := v.Edit(ctx, v.who, in.ID, e)
	return toChange(c), err
}

func removePiece(ctx context.Context, v visit, in pieceRef) (change, error) {
	c, err := v.Remove(ctx, v.who, in.ID)
	return toChange(c), err
}

func undoChange(ctx context.Context, v visit, in changeRef) (change, error) {
	c, err := v.Undo(ctx, v.who, in.ID)
	return toChange(c), err
}

func showHistory(ctx context.Context, v visit, in historyInput) (history, error) {
	changes, err := v.History(ctx, in.ID, in.limit())
	out := history{Changes: []change{}}
	for _, c := range changes {
		out.Changes = append(out.Changes, toChange(c))
	}
	return out, err
}

func toChange(c domain.Change) change {
	out := change{ID: c.ID, When: c.When.Format(time.RFC3339), Who: c.Who, Action: string(c.Action), After: piece(c.After)}
	if c.Before != nil {
		p := piece(*c.Before)
		out.Before = &p
	}
	return out
}
