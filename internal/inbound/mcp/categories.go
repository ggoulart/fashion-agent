package mcp

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/clean"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	categoryLists struct {
		Types     []string `json:"types"`
		Groups    []group  `json:"groups" jsonschema:"where each type appears on the site"`
		Brands    []string `json:"brands"`
		Colors    []string `json:"colors"`
		Weathers  []string `json:"weathers"`
		Occasions []string `json:"occasions"`
	}
	group struct {
		Name  string   `json:"name"`
		Types []string `json:"types"`
	}
	newCategory struct {
		categoryRef
		Group string `json:"group,omitempty" jsonschema:"required for a type: one of the groups in list_categories"`
	}
	categoryRef struct {
		Kind string `json:"kind" jsonschema:"type, brand, color or occasion"`
		Name string `json:"name"`
	}
)

func addCategoryTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "list_categories", Title: "Listar categorias", Annotations: readOnly,
		Description: "Lists the only names accepted for type, brand, colors, weathers and occasions. Call it before adding or editing a piece.",
	}, answering(cfg, listCategories))

	sdk.AddTool(s, &sdk.Tool{
		Name: "create_category", Title: "Criar categoria", Annotations: writes,
		Description: "Adds a name, in Portuguese, to the list of types, brands, colors or occasions. remove_category takes it back. " +
			"A new type also needs an existing group, which tells where it appears on the site. " +
			"Use it only when no name in the list fits and after the person confirms the new name.",
	}, answering(cfg, createCategory))

	sdk.AddTool(s, &sdk.Tool{
		Name: "remove_category", Title: "Remover categoria", Annotations: removes,
		Description: "Takes off the list a type, brand, color or occasion that no piece or look uses, for example a name created by mistake. Confirm with the person first.",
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
