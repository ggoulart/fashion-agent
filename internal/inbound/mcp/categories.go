package mcp

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/clean"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	categoryLists struct {
		Types     []string `json:"tipos"`
		Groups    []group  `json:"grupos" jsonschema:"onde cada tipo aparece no site"`
		Brands    []string `json:"marcas"`
		Colors    []string `json:"cores"`
		Weathers  []string `json:"temperaturas"`
		Occasions []string `json:"ocasioes"`
	}
	group struct {
		Name  string   `json:"nome"`
		Types []string `json:"tipos"`
	}
	newCategory struct {
		categoryRef
		Group string `json:"grupo,omitempty" jsonschema:"obrigatório para tipo: um dos grupos de listar_categorias"`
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
			"Um tipo novo precisa também de um grupo já existente, que diz onde ele aparece no site. " +
			"Use só quando nenhum nome da lista servir e depois que a pessoa confirmar o nome novo.",
	}, answering(cfg, createCategory))

	sdk.AddTool(s, &sdk.Tool{
		Name: "remover_categoria", Title: "Remover categoria", Annotations: removes,
		Description: "Tira da lista um tipo, marca, cor ou ocasião que nenhuma peça ou look usa, por exemplo um nome criado por engano. Confirme com a pessoa antes.",
	}, answering(cfg, removeCategory))
}

func listCategories(ctx context.Context, v visit, _ empty) (categoryLists, error) {
	all, err := v.Categories(ctx)
	if err != nil {
		return categoryLists{}, err
	}
	known, err := v.Groups(ctx)
	groups := make([]group, len(known))
	for i, g := range known {
		groups[i] = group{g.Name, g.Types}
	}
	return categoryLists{
		Types: all[domain.Types], Groups: groups, Brands: all[domain.Brands], Colors: all[domain.Colors],
		Weathers: all[domain.Weathers], Occasions: all[domain.Occasions],
	}, err
}

func createCategory(ctx context.Context, v visit, in newCategory) (newCategory, error) {
	kind, name, err := in.parse()
	if err != nil {
		return in, err
	}
	if kind != domain.Brands {
		name = clean.Capitalize(name)
	}
	out := newCategory{categoryRef: categoryRef{string(kind), name}}
	if kind == domain.Types {
		out.Group = in.Group
	}
	return out, v.CreateCategory(ctx, domain.Category{Kind: kind, Name: name, Group: out.Group})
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
	var c clean.Fields
	name := c.Text(in.Name)
	return kind, name, c.Err
}
