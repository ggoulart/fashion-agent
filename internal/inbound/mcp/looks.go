package mcp

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/clean"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	look struct {
		ID        int64       `json:"id" jsonschema:"número do look"`
		Name      string      `json:"nome"`
		Note      string      `json:"observacao"`
		Occasions []string    `json:"ocasioes"`
		Pieces    []lookPiece `json:"pecas"`
		Missing   []int64     `json:"pecas_removidas" jsonschema:"números das peças do look que saíram do closet; ofereça trocar"`
		GoodTo    *int64      `json:"serve_ate" jsonschema:"menor temperatura, em °C, para a qual o look serve; nulo se não se sabe"`
		Removed   bool        `json:"removido"`
		usage
	}
	lookPiece struct {
		ID   int64  `json:"id"`
		Name string `json:"peca"`
	}
	lookChange struct {
		Before *look `json:"antes,omitempty"`
		After  look  `json:"depois"`
	}
	listLooksInput struct {
		Removed bool `json:"removidos,omitempty" jsonschema:"true lista só os looks removidos"`
	}
	lookList struct {
		Total int    `json:"total"`
		Looks []look `json:"looks"`
	}
	saveLookInput struct {
		Name      string   `json:"nome" jsonschema:"nome curto, por exemplo: Jantar de inverno"`
		Pieces    []int64  `json:"pecas" jsonschema:"números das peças, de 2 a 12, nesta ordem: casaco, parte de cima, parte de baixo, calçado e acessórios; o site mostra as 4 primeiras na capa"`
		Occasions []string `json:"ocasioes,omitempty" jsonschema:"ocasiões de listar_categorias"`
		Note      string   `json:"observacao,omitempty" jsonschema:"como usar, por exemplo: camisa por fora da calça"`
	}
	editLookInput struct {
		ID        int64    `json:"id" jsonschema:"número do look"`
		Name      *string  `json:"nome,omitempty"`
		Pieces    []int64  `json:"pecas,omitempty" jsonschema:"a lista completa, que substitui a atual, na mesma ordem de salvar_look"`
		Occasions []string `json:"ocasioes,omitempty" jsonschema:"a lista completa, que substitui a atual"`
		Note      *string  `json:"observacao,omitempty" jsonschema:"texto vazio apaga"`
		Removed   *bool    `json:"removido,omitempty" jsonschema:"false traz de volta um look removido"`
	}
	lookRef struct {
		ID int64 `json:"id" jsonschema:"número do look"`
	}
)

func addLookTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "listar_looks", Title: "Listar looks", Annotations: readOnly,
		Description: "Lista os looks que a pessoa salvou, com as peças e a menor temperatura para a qual cada um serve. " + usageRule,
	}, answering(cfg, listLooks))

	sdk.AddTool(s, &sdk.Tool{
		Name: "salvar_look", Title: "Salvar look", Annotations: writes,
		Description: "Guarda um look com peças do closet, para aparecer no site. Use só quando a pessoa pedir ou aceitar salvar, depois de mostrar o nome e as peças.",
	}, answering(cfg, saveLook))

	sdk.AddTool(s, &sdk.Tool{
		Name: "editar_look", Title: "Editar look", Annotations: writes,
		Description: "Altera um look salvo. Envie só os campos que mudam. desfazer não vale para looks: para voltar atrás, envie de novo os valores de antes.",
	}, answering(cfg, editLook))

	sdk.AddTool(s, &sdk.Tool{
		Name: "remover_look", Title: "Remover look", Annotations: removes,
		Description: "Tira um look da lista; as peças continuam no closet. Confirme antes. Dá para trazer de volta com editar_look.",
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
