package mcp

import (
	"context"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// The structs below fix the names Claude sees. Those converted to a domain
// type must keep its fields, in the same order.
type (
	piece struct {
		ID         int64             `json:"id" jsonschema:"o número da peça, que a pessoa vê no site"`
		Name       string            `json:"peca"`
		Type       string            `json:"tipo"`
		Colors     []string          `json:"cores"`
		Weathers   []string          `json:"temperaturas"`
		Occasions  []string          `json:"ocasioes"`
		Brand      string            `json:"marca"`
		Doubt      string            `json:"conferir" jsonschema:"dúvida ainda em aberto sobre a peça"`
		Link       string            `json:"link" jsonschema:"endereço da peça na loja"`
		LinkText   string            `json:"link_texto" jsonschema:"texto do link, como o nome do produto na loja"`
		PriceCents int64             `json:"preco_centavos" jsonschema:"preço em centavos de euro: 4300 é €43,00; 0 se não se sabe"`
		Details    map[string]string `json:"detalhes" jsonschema:"ficha da loja, por exemplo Material: 100% algodão"`
		Official   bool              `json:"foto_oficial" jsonschema:"true se a primeira foto é a da loja"`
		Photos     []string          `json:"fotos" jsonschema:"foto_id de cada foto"`
		Removed    bool              `json:"removida"`
	}
	change struct {
		ID     int64  `json:"mudanca_id"`
		When   string `json:"quando"`
		Who    string `json:"quem"`
		Action string `json:"acao" jsonschema:"adicionou, editou, removeu ou desfez"`
		Before *piece `json:"antes,omitempty"`
		After  piece  `json:"depois"`
	}
	listInput struct {
		Text     string `json:"busca,omitempty" jsonschema:"palavras em qualquer campo; todas precisam aparecer"`
		Type     string `json:"tipo,omitempty"`
		Color    string `json:"cor,omitempty"`
		Weather  string `json:"temp,omitempty" jsonschema:"calor, meia estação ou frio"`
		Occasion string `json:"ocasiao,omitempty"`
		Removed  bool   `json:"removidas,omitempty" jsonschema:"true lista só as peças removidas"`
	}
	pieceList struct {
		Total  int     `json:"total"`
		Pieces []piece `json:"pecas"`
	}
	addInput struct {
		Name       string            `json:"peca" jsonschema:"nome curto da peça, por exemplo: Calça jeans reta"`
		Type       string            `json:"tipo" jsonschema:"categoria, por exemplo: Blusa, Calça, Vestido, Casaco"`
		Colors     []string          `json:"cores,omitempty" jsonschema:"uma cor por item, a principal primeiro; preto e branco são dois itens"`
		Weathers   []string          `json:"temperaturas,omitempty" jsonschema:"Calor, Meia estação, Frio ou Camada"`
		Occasions  []string          `json:"ocasioes,omitempty" jsonschema:"por exemplo: Dia a dia, Home office, Formal, Designer, Fashion, Básico"`
		Brand      string            `json:"marca,omitempty"`
		Doubt      string            `json:"conferir,omitempty" jsonschema:"dúvida que ficou em aberto; vazio se não há"`
		Link       string            `json:"link,omitempty" jsonschema:"endereço completo da peça na loja, com https://"`
		LinkText   string            `json:"link_texto,omitempty" jsonschema:"nome do produto na loja, sem o preço"`
		PriceCents int64             `json:"preco_centavos,omitempty" jsonschema:"preço atual em centavos de euro: 4300 é €43,00"`
		Details    map[string]string `json:"detalhes,omitempty" jsonschema:"ficha da loja, por exemplo Material: 100% algodão"`
		Official   bool              `json:"foto_oficial,omitempty" jsonschema:"true se a primeira foto é a da loja"`
		Photos     []string          `json:"fotos,omitempty" jsonschema:"foto_id das fotos já enviadas"`
	}
	editInput struct {
		ID           int64             `json:"id" jsonschema:"número da peça"`
		Name         *string           `json:"peca,omitempty"`
		Type         *string           `json:"tipo,omitempty"`
		Colors       []string          `json:"cores,omitempty" jsonschema:"a lista completa, que substitui a atual; uma cor por item, a principal primeiro"`
		Weathers     []string          `json:"temperaturas,omitempty" jsonschema:"a lista completa, que substitui a atual"`
		Occasions    []string          `json:"ocasioes,omitempty" jsonschema:"a lista completa, que substitui a atual"`
		Brand        *string           `json:"marca,omitempty"`
		Doubt        *string           `json:"conferir,omitempty" jsonschema:"texto vazio quando a dúvida for resolvida"`
		Link         *string           `json:"link,omitempty" jsonschema:"endereço completo da peça na loja, com https://; vazio apaga também o link_texto"`
		LinkText     *string           `json:"link_texto,omitempty" jsonschema:"nome do produto na loja, sem o preço"`
		PriceCents   *int64            `json:"preco_centavos,omitempty" jsonschema:"preço atual em centavos de euro: 4300 é €43,00; 0 apaga"`
		Details      map[string]string `json:"detalhes,omitempty" jsonschema:"só os itens da ficha que mudam; texto vazio apaga o item"`
		Official     *bool             `json:"foto_oficial,omitempty" jsonschema:"true se a primeira foto é a da loja"`
		AddPhotos    []string          `json:"adicionar_fotos,omitempty" jsonschema:"foto_id a acrescentar"`
		RemovePhotos []string          `json:"retirar_fotos,omitempty" jsonschema:"foto_id a retirar da peça"`
	}
	pieceRef struct {
		ID int64 `json:"id" jsonschema:"número da peça"`
	}
	historyInput struct {
		ID    int64 `json:"id,omitempty" jsonschema:"número da peça; sem ele, mostra todas"`
		Limit int   `json:"limite,omitempty" jsonschema:"quantas mudanças mostrar, até 100; o padrão é 20"`
	}
	history struct {
		Changes []change `json:"mudancas"`
	}
	changeRef struct {
		ID int64 `json:"mudanca_id"`
	}
)

func toChange(c domain.Change) change {
	out := change{ID: c.ID, When: c.When.Format(time.RFC3339), Who: c.Who, Action: string(c.Action), After: piece(c.After)}
	if c.Before != nil {
		p := piece(*c.Before)
		out.Before = &p
	}
	return out
}

func addPieceTools(s *sdk.Server, cfg Config) {
	no, yes := false, true
	readOnly := &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &no}
	// Every change can be undone, so only removal asks to be treated as destructive.
	writes := &sdk.ToolAnnotations{DestructiveHint: &no, OpenWorldHint: &no}
	removes := &sdk.ToolAnnotations{DestructiveHint: &yes, OpenWorldHint: &no}

	done := func(c domain.Change, err error) (*sdk.CallToolResult, change, error) {
		if err != nil {
			return nil, change{}, publicError(cfg.Logger, err)
		}
		return nil, toChange(c), nil
	}
	sdk.AddTool(s, &sdk.Tool{
		Name: "listar_pecas", Title: "Listar peças", Annotations: readOnly,
		Description: "Lista as peças do closet. Os filtros são opcionais e ignoram acentos e maiúsculas.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, in listInput) (*sdk.CallToolResult, pieceList, error) {
		closet, err := cfg.closet(ctx, req)
		if err != nil {
			return nil, pieceList{}, err
		}
		found, err := closet.Search(ctx, domain.Filter(in))
		if err != nil {
			return nil, pieceList{}, publicError(cfg.Logger, err)
		}
		out := pieceList{Total: len(found), Pieces: []piece{}}
		for _, p := range found {
			out.Pieces = append(out.Pieces, piece(p))
		}
		return nil, out, nil
	})

	sdk.AddTool(s, &sdk.Tool{
		Name: "adicionar_peca", Title: "Adicionar peça", Annotations: writes,
		Description: "Cadastra uma peça nova. Use depois que a pessoa confirmar a classificação.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, in addInput) (*sdk.CallToolResult, change, error) {
		closet, err := cfg.closet(ctx, req)
		if err != nil {
			return nil, change{}, err
		}
		return done(closet.Add(ctx, account(req), domain.Piece{
			Name: in.Name, Type: in.Type, Colors: in.Colors, Weathers: in.Weathers, Occasions: in.Occasions,
			Brand: in.Brand, Doubt: in.Doubt, Link: in.Link, LinkText: in.LinkText, PriceCents: in.PriceCents, Details: in.Details, Official: in.Official, Photos: in.Photos,
		}))
	})

	sdk.AddTool(s, &sdk.Tool{
		Name: "editar_peca", Title: "Editar peça", Annotations: writes,
		Description: "Altera uma peça. Envie só os campos que mudam; texto ou lista vazia apaga o campo. Prefira os tipos, cores e marcas que já existem.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, in editInput) (*sdk.CallToolResult, change, error) {
		closet, err := cfg.closet(ctx, req)
		if err != nil {
			return nil, change{}, err
		}
		return done(closet.Edit(ctx, account(req), in.ID, domain.Edit{
			Name: in.Name, Type: in.Type, Colors: in.Colors, Weathers: in.Weathers, Occasions: in.Occasions,
			Brand: in.Brand, Doubt: in.Doubt, Link: in.Link, LinkText: in.LinkText, PriceCents: in.PriceCents, Details: in.Details, Official: in.Official, AddPhotos: in.AddPhotos, RemovePhotos: in.RemovePhotos,
		}))
	})

	sdk.AddTool(s, &sdk.Tool{
		Name: "remover_peca", Title: "Remover peça", Annotations: removes,
		Description: "Tira uma peça do closet. Dá para trazer de volta com desfazer.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, in pieceRef) (*sdk.CallToolResult, change, error) {
		closet, err := cfg.closet(ctx, req)
		if err != nil {
			return nil, change{}, err
		}
		return done(closet.Remove(ctx, account(req), in.ID))
	})

	sdk.AddTool(s, &sdk.Tool{
		Name: "historico", Title: "Ver histórico", Annotations: readOnly,
		Description: "Mostra as últimas mudanças, da mais nova para a mais antiga, com o mudanca_id usado em desfazer.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, in historyInput) (*sdk.CallToolResult, history, error) {
		closet, err := cfg.closet(ctx, req)
		if err != nil {
			return nil, history{}, err
		}
		changes, err := closet.History(ctx, in.ID, in.Limit)
		if err != nil {
			return nil, history{}, publicError(cfg.Logger, err)
		}
		out := history{Changes: []change{}}
		for _, c := range changes {
			out.Changes = append(out.Changes, toChange(c))
		}
		return nil, out, nil
	})

	sdk.AddTool(s, &sdk.Tool{
		Name: "desfazer", Title: "Desfazer mudança", Annotations: writes,
		Description: "Desfaz uma mudança (inclusive uma remoção), se a peça não mudou depois dela.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, in changeRef) (*sdk.CallToolResult, change, error) {
		closet, err := cfg.closet(ctx, req)
		if err != nil {
			return nil, change{}, err
		}
		return done(closet.Undo(ctx, account(req), in.ID))
	})
}

// closet opens the closet of the person who logged in. It is the only way the
// tools reach one, and nothing Claude sends can choose another.
func (cfg Config) closet(ctx context.Context, req *sdk.CallToolRequest) (*domain.Closet, error) {
	c, err := cfg.Closets.Of(ctx, account(req))
	if err != nil {
		return nil, publicError(cfg.Logger, err)
	}
	return c, nil
}

// LocalAccount stands for whoever connects when the login is turned off.
const LocalAccount = "local@localhost"

// account is the e-mail Cloudflare Access verified for this request.
func account(req *sdk.CallToolRequest) string {
	if req.Extra != nil && req.Extra.TokenInfo != nil {
		if email, _ := req.Extra.TokenInfo.Extra["email"].(string); email != "" {
			return email
		}
	}
	return LocalAccount
}

// publicErrors carry messages written for the person.
var publicErrors = []error{
	domain.ErrPieceNotFound, domain.ErrNoChange, domain.ErrNoName, domain.ErrTextTooLong, domain.ErrBadLink, domain.ErrBadPrice, domain.ErrTooManyNames, domain.ErrTooManyDetails, domain.ErrTooManyPhotos,
	domain.ErrChangeNotFound, domain.ErrConflict, domain.ErrNoCloset,
	domain.ErrPhotoUnsupported, domain.ErrPhotoTooLarge, domain.ErrPhotoNotFound,
}
