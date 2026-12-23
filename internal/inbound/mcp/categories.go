package mcp

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	categoryLists struct {
		Types     []string `json:"tipos"`
		Brands    []string `json:"marcas"`
		Colors    []string `json:"cores"`
		Weathers  []string `json:"temperaturas"`
		Occasions []string `json:"ocasioes"`
	}
	categoryRef struct {
		Kind string `json:"categoria" jsonschema:"tipo, marca, cor ou ocasiao"`
		Name string `json:"nome"`
	}
)

func addCategoryTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "listar_categorias", Title: "Listar categorias", Annotations: readOnly,
		Description: "Lista os únicos nomes aceitos em tipo, marca, cores, temperaturas e ocasiões. Chame antes de adicionar ou editar uma peça.",
	}, answering(cfg, listCategories))

	sdk.AddTool(s, &sdk.Tool{
		Name: "criar_categoria", Title: "Criar categoria", Annotations: writes,
		Description: "Acrescenta um nome à lista de tipos, marcas, cores ou ocasiões. remover_categoria desfaz. " +
			"Use só quando nenhum nome da lista servir e depois que a pessoa confirmar o nome novo.",
	}, answering(cfg, createCategory))

	sdk.AddTool(s, &sdk.Tool{
		Name: "remover_categoria", Title: "Remover categoria", Annotations: removes,
		Description: "Tira da lista um tipo, marca, cor ou ocasião que nenhuma peça usa, por exemplo um nome criado por engano. Confirme com a pessoa antes.",
	}, answering(cfg, removeCategory))
}

func listCategories(ctx context.Context, v visit, _ empty) (categoryLists, error) {
	all, err := v.Categories(ctx)
	return categoryLists{
		Types: all[domain.Types], Brands: all[domain.Brands], Colors: all[domain.Colors],
		Weathers: all[domain.Weathers], Occasions: all[domain.Occasions],
	}, err
}

func createCategory(ctx context.Context, v visit, in categoryRef) (categoryRef, error) {
	kind, name, err := in.parse()
	if err != nil {
		return in, err
	}
	if kind != domain.Brands {
		name = capitalize(name)
	}
	return categoryRef{string(kind), name}, v.CreateCategory(ctx, kind, name)
}

func removeCategory(ctx context.Context, v visit, in categoryRef) (categoryRef, error) {
	kind, name, err := in.parse()
	if err != nil {
		return in, err
	}
	return categoryRef{string(kind), name}, v.RemoveCategory(ctx, kind, name)
}

func (in categoryRef) parse() (domain.Kind, string, error) {
	kind, err := domain.ParseKind(in.Kind)
	if err != nil {
		return "", "", err
	}
	var c cleaner
	name := c.text(in.Name)
	return kind, name, c.err
}
