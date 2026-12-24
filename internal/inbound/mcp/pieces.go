package mcp

import (
	"context"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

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
		Layer      int64             `json:"posicao" jsonschema:"1 na pele, 2 no meio, 3 por fora; 0 se não se sabe"`
		Warmth     int64             `json:"aquece" jsonschema:"quantos °C a peça esquenta além de uma camiseta; 0 se não se sabe"`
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
	listedPiece struct {
		piece
		usage
	}
	pieceList struct {
		Total  int           `json:"total"`
		Tshirt int64         `json:"so_de_camiseta" jsonschema:"menor temperatura, em °C, em que a pessoa fica bem só de camiseta; 0 se não se sabe"`
		Pieces []listedPiece `json:"pecas"`
	}
	addInput struct {
		Name       string            `json:"peca" jsonschema:"nome curto da peça, por exemplo: Calça jeans reta"`
		Type       string            `json:"tipo" jsonschema:"um dos tipos de listar_categorias"`
		Colors     []string          `json:"cores,omitempty" jsonschema:"cores de listar_categorias, uma por item, a principal primeiro"`
		Weathers   []string          `json:"temperaturas,omitempty" jsonschema:"temperaturas de listar_categorias"`
		Occasions  []string          `json:"ocasioes,omitempty" jsonschema:"ocasiões de listar_categorias"`
		Brand      string            `json:"marca,omitempty" jsonschema:"uma das marcas de listar_categorias"`
		Doubt      string            `json:"conferir,omitempty" jsonschema:"dúvida que ficou em aberto; vazio se não há"`
		Link       string            `json:"link,omitempty" jsonschema:"endereço completo da peça na loja, com https://"`
		LinkText   string            `json:"link_texto,omitempty" jsonschema:"nome do produto na loja, sem o preço"`
		PriceCents int64             `json:"preco_centavos,omitempty" jsonschema:"preço atual em centavos de euro: 4300 é €43,00"`
		Layer      int64             `json:"posicao,omitempty" jsonschema:"1 na pele, 2 no meio, 3 por fora"`
		Warmth     int64             `json:"aquece,omitempty" jsonschema:"quantos °C a peça esquenta além de uma camiseta, de 1 a 30"`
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
		Layer        *int64            `json:"posicao,omitempty" jsonschema:"1 na pele, 2 no meio, 3 por fora; 0 apaga"`
		Warmth       *int64            `json:"aquece,omitempty" jsonschema:"quantos °C a peça esquenta além de uma camiseta, de 1 a 30; 0 apaga"`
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
	tshirtTemp struct {
		Degrees int64 `json:"graus" jsonschema:"menor temperatura, em °C, em que a pessoa fica bem só de camiseta"`
	}
	changeRef struct {
		ID int64 `json:"mudanca_id"`
	}
)

const dressingRule = `Para escolher roupa para uma temperatura, some o aquece das peças do tronco: a combinação serve até so_de_camiseta menos essa soma.
Use no máximo uma peça por posicao: 1 na pele, 2 no meio, 3 por fora. Exemplo: quem fica bem só de camiseta com 22 °C, com um fleece de 5 e um casaco de 9, fica bem até 8 °C.
É uma estimativa: vento e chuva pedem mais. Valor 0 quer dizer que não se sabe; se faltar em casacos, avise e ofereça sugerir.`

const warmthRule = `Preencha posicao e aquece só em peças do tronco que esquentam mais que uma camiseta: sugira comparando com peças que já têm o valor e confirme com a pessoa. Se ela contar que passou frio ou calor, sugira o ajuste.`

func addPieceTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "listar_pecas", Title: "Listar peças", Annotations: readOnly,
		Description: "Lista as peças do closet. Os filtros são opcionais e ignoram acentos e maiúsculas. " + dressingRule + "\n" + usageRule,
	}, answering(cfg, listPieces))

	sdk.AddTool(s, &sdk.Tool{
		Name: "adicionar_peca", Title: "Adicionar peça", Annotations: writes,
		Description: "Cadastra uma peça nova, com os nomes de listar_categorias. Use depois que a pessoa confirmar a classificação. " + warmthRule,
	}, answering(cfg, addPiece))

	sdk.AddTool(s, &sdk.Tool{
		Name: "editar_peca", Title: "Editar peça", Annotations: writes,
		Description: "Altera uma peça. Envie só os campos que mudam; texto ou lista vazia apaga o campo. Tipo, marca, cores, temperaturas e ocasiões precisam estar em listar_categorias. " + warmthRule,
	}, answering(cfg, editPiece))

	sdk.AddTool(s, &sdk.Tool{
		Name: "remover_peca", Title: "Remover peça", Annotations: removes,
		Description: "Tira uma peça do closet. Dá para trazer de volta com desfazer.",
	}, answering(cfg, removePiece))

	sdk.AddTool(s, &sdk.Tool{
		Name: "historico", Title: "Ver histórico", Annotations: readOnly,
		Description: "Mostra as últimas mudanças, da mais nova para a mais antiga, com o mudanca_id usado em desfazer.",
	}, answering(cfg, showHistory))

	sdk.AddTool(s, &sdk.Tool{
		Name: "desfazer", Title: "Desfazer mudança", Annotations: writes,
		Description: "Desfaz uma mudança (inclusive uma remoção), se a peça não mudou depois dela.",
	}, answering(cfg, undoChange))

	sdk.AddTool(s, &sdk.Tool{
		Name: "ajustar_so_de_camiseta", Title: "Ajustar temperatura só de camiseta", Annotations: writes,
		Description: "Muda a menor temperatura em que a pessoa fica bem só de camiseta, o ponto de partida da conta de frio. Use quando ela disser esse número.",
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
