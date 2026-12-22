// Package mcp exposes the closet to Claude as an MCP server.
package mcp

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ggoulart/fashion-agent/internal/photos"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const instructions = `Closet é o guarda-roupa digital da pessoa usuária. Responda em português.
Para cadastrar uma foto, chame adicionar_foto: abre uma caixa na conversa onde a pessoa escolhe a imagem.
Uma foto anexada ao chat não chega a este servidor.
Depois que a foto for enviada, chame ver_foto com o foto_id, sugira tipo, cor, temperatura e ocasião, e peça confirmação.
Esta é uma versão de teste: as peças listadas são exemplos e a classificação ainda não é salva.`

//go:embed testdata/pecas.json
var samplePieces []byte

type Piece struct {
	N       int    `json:"n"`
	Peca    string `json:"peca"`
	Tipo    string `json:"tipo"`
	Cor     string `json:"cor"`
	Temp    string `json:"temp"`
	Ocasiao string `json:"ocasiao"`
}

type Config struct {
	Photos *photos.Store
	Logger *slog.Logger
	// Uploads enables one-time upload links. Nil turns them off.
	Uploads *Uploads
}

type (
	empty  struct{}
	pieces struct {
		Pecas []Piece `json:"pecas"`
	}
	photoRef struct {
		FotoID string `json:"foto_id" jsonschema:"identificador da foto"`
	}
	photoData struct {
		ImagemBase64 string `json:"imagem_base64" jsonschema:"imagem JPEG ou PNG em base64"`
	}
)

// NewHandler returns the MCP endpoint. It does no authentication itself.
func NewHandler(cfg Config) (http.Handler, error) {
	var sample []Piece
	if err := json.Unmarshal(samplePieces, &sample); err != nil {
		return nil, err
	}
	page, err := photoBoxHTML()
	if err != nil {
		return nil, err
	}

	caps := &sdk.ServerCapabilities{}
	caps.AddExtension("io.modelcontextprotocol/ui", map[string]any{"mimeTypes": []string{uiMIMEType}})
	s := sdk.NewServer(
		&sdk.Implementation{Name: "closet", Title: "Closet", Version: "0.1.0"},
		&sdk.ServerOptions{Instructions: instructions, Capabilities: caps, Logger: cfg.Logger},
	)
	no := false
	readOnly := &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &no}
	adds := &sdk.ToolAnnotations{DestructiveHint: &no, OpenWorldHint: &no}

	sdk.AddTool(s, &sdk.Tool{
		Name: "ping", Title: "Testar conexão", Annotations: readOnly,
		Description: "Confirma que o closet está acessível e com qual conta a pessoa entrou.",
	}, func(_ context.Context, req *sdk.CallToolRequest, _ empty) (*sdk.CallToolResult, any, error) {
		who := "sem login (modo local)"
		if req.Extra != nil && req.Extra.TokenInfo != nil {
			who, _ = req.Extra.TokenInfo.Extra["email"].(string)
		}
		return text("Closet no ar. Conta: " + who), nil, nil
	})

	sdk.AddTool(s, &sdk.Tool{
		Name: "listar_pecas", Title: "Listar peças", Annotations: readOnly,
		Description: "Lista as peças do closet (por enquanto, exemplos fictícios).",
	}, func(context.Context, *sdk.CallToolRequest, empty) (*sdk.CallToolResult, pieces, error) {
		return nil, pieces{Pecas: sample}, nil
	})

	sdk.AddTool(s, &sdk.Tool{
		Name: "adicionar_foto", Title: "Adicionar foto", Annotations: readOnly,
		Description: "Abre na conversa uma caixa para a pessoa escolher a foto de uma peça. Aguarde ela enviar.",
		Meta: sdk.Meta{
			"ui":             map[string]any{"resourceUri": photoBoxURI},
			"ui/resourceUri": photoBoxURI, // older hosts
		},
	}, func(context.Context, *sdk.CallToolRequest, empty) (*sdk.CallToolResult, any, error) {
		return text("Caixa de foto aberta. Aguarde a pessoa escolher e enviar a imagem."), nil, nil
	})

	sdk.AddTool(s, &sdk.Tool{
		Name: "salvar_foto", Title: "Salvar foto", Annotations: adds,
		Description: "Usada pela caixa de foto para enviar a imagem escolhida.",
		// Only the photo box may call it; the model can't produce the bytes.
		Meta: sdk.Meta{"ui": map[string]any{"visibility": []string{"app"}}},
	}, func(_ context.Context, _ *sdk.CallToolRequest, in photoData) (*sdk.CallToolResult, photoRef, error) {
		raw, err := base64.StdEncoding.DecodeString(in.ImagemBase64)
		if err != nil {
			return nil, photoRef{}, errors.New("imagem inválida")
		}
		id := photos.NewID()
		if err := cfg.Photos.Save(id, raw); err != nil {
			return nil, photoRef{}, publicError(cfg.Logger, err)
		}
		return nil, photoRef{FotoID: id}, nil
	})

	sdk.AddTool(s, &sdk.Tool{
		Name: "ver_foto", Title: "Ver foto", Annotations: readOnly,
		Description: "Mostra ao Claude uma foto já enviada, para classificar a peça.",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in photoRef) (*sdk.CallToolResult, any, error) {
		jpg, err := cfg.Photos.Load(in.FotoID)
		if err != nil {
			return nil, nil, publicError(cfg.Logger, err)
		}
		return &sdk.CallToolResult{Content: []sdk.Content{
			&sdk.ImageContent{Data: jpg, MIMEType: "image/jpeg"},
		}}, nil, nil
	})

	if cfg.Uploads != nil {
		sdk.AddTool(s, &sdk.Tool{
			Name: "criar_link_upload", Title: "Criar link de upload", Annotations: adds,
			Description: "Cria um link que aceita uma única foto por 5 minutos. Para uma foto anexada ao chat, " +
				"envie com: curl -F foto=@ARQUIVO LINK. Também pode ser aberto no navegador pela pessoa.",
		}, func(context.Context, *sdk.CallToolRequest, empty) (*sdk.CallToolResult, uploadLink, error) {
			link, err := cfg.Uploads.create()
			return nil, link, err
		})
	}

	s.AddResource(&sdk.Resource{URI: photoBoxURI, Name: "caixa-de-foto", MIMEType: uiMIMEType},
		func(context.Context, *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
			return &sdk.ReadResourceResult{Contents: []*sdk.ResourceContents{
				{URI: photoBoxURI, MIMEType: uiMIMEType, Text: page},
			}}, nil
		})

	return sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return s },
		&sdk.StreamableHTTPOptions{
			Stateless:    true,
			JSONResponse: true,
			Logger:       cfg.Logger,
			// Base64 adds a third; leave room for the JSON around it.
			MaxRequestBodyBytes: photos.MaxUploadBytes*4/3 + 64<<10,
		},
	), nil
}

func text(s string) *sdk.CallToolResult {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: s}}}
}

// publicError passes on errors the person can act on and hides the rest.
func publicError(log *slog.Logger, err error) error {
	for _, known := range []error{photos.ErrUnsupported, photos.ErrTooLarge, photos.ErrNotFound} {
		if errors.Is(err, known) {
			return known
		}
	}
	log.Error("photo storage failed", "err", err)
	return fmt.Errorf("não foi possível acessar a foto")
}

func trimSlash(s string) string { return strings.TrimRight(s, "/") }
