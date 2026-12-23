package mcp

import (
	"context"
	"encoding/base64"

	"github.com/ggoulart/fashion-agent/internal/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const errBadImage = domain.UserError("imagem inválida")

type (
	photoRef struct {
		FotoID string `json:"foto_id" jsonschema:"identificador da foto"`
	}
	photoData struct {
		ImagemBase64 string `json:"imagem_base64" jsonschema:"imagem JPEG ou PNG em base64"`
	}
)

func addPhotoTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "adicionar_foto", Title: "Adicionar foto", Annotations: readOnly,
		Description: "Abre na conversa uma caixa para a pessoa escolher a foto de uma peça. Aguarde ela enviar.",
		Meta: sdk.Meta{
			"ui":             map[string]any{"resourceUri": photoBoxURI},
			"ui/resourceUri": photoBoxURI, // older hosts
		},
	}, openPhotoBox)

	sdk.AddTool(s, &sdk.Tool{
		Name: "salvar_foto", Title: "Salvar foto", Annotations: writes,
		Description: "Usada pela caixa de foto para enviar a imagem escolhida.",
		Meta:        sdk.Meta{"ui": map[string]any{"visibility": []string{"app"}}},
	}, answering(cfg, savePhoto))

	sdk.AddTool(s, &sdk.Tool{
		Name: "ver_foto", Title: "Ver foto", Annotations: readOnly,
		Description: "Mostra ao Claude uma foto já enviada, para classificar a peça.",
	}, visiting(cfg, viewPhoto))

	if cfg.Uploads != nil {
		sdk.AddTool(s, &sdk.Tool{
			Name: "criar_link_upload", Title: "Criar link de upload", Annotations: writes,
			Description: "Cria um link que aceita uma única foto por 5 minutos. Para uma foto anexada ao chat, " +
				"envie com: curl -F foto=@ARQUIVO LINK. Também pode ser aberto no navegador pela pessoa.",
		}, answering(cfg, func(_ context.Context, v visit, _ empty) (uploadLink, error) { return cfg.Uploads.create(v.Closet) }))
	}
}

func openPhotoBox(context.Context, *sdk.CallToolRequest, empty) (*sdk.CallToolResult, any, error) {
	return text("Caixa de foto aberta. Aguarde a pessoa escolher e enviar a imagem."), nil, nil
}

func savePhoto(_ context.Context, v visit, in photoData) (photoRef, error) {
	raw, err := base64.StdEncoding.DecodeString(in.ImagemBase64)
	if err != nil {
		return photoRef{}, errBadImage
	}
	id := domain.NewPhotoID()
	return photoRef{FotoID: id}, v.SavePhoto(id, raw)
}

func viewPhoto(_ context.Context, v visit, in photoRef) (*sdk.CallToolResult, any, error) {
	jpg, err := v.Photo(in.FotoID)
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.ImageContent{Data: jpg, MIMEType: "image/jpeg"}}}, nil, err
}
