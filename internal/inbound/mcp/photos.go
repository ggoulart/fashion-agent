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
		PhotoID string `json:"photo_id" jsonschema:"identifier of the photo"`
	}
	photoList struct {
		Total int      `json:"total"`
		IDs   []string `json:"photo_ids"`
	}
	photoData struct {
		ImageBase64 string `json:"image_base64" jsonschema:"JPEG or PNG image in base64"`
	}
)

func addPhotoTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "add_photo", Title: "Adicionar foto", Annotations: readOnly,
		Description: "Opens a box in the conversation where the person picks one or more photos, up to 30 at a time, of the same piece or of different ones. Wait for them to send.",
		Meta: sdk.Meta{
			"ui":             map[string]any{"resourceUri": photoBoxURI},
			"ui/resourceUri": photoBoxURI, // older hosts
		},
	}, openPhotoBox)

	sdk.AddTool(s, &sdk.Tool{
		Name: "save_photo", Title: "Salvar foto", Annotations: writes,
		Description: "Used by the photo box to send the chosen image.",
		Meta:        sdk.Meta{"ui": map[string]any{"visibility": []string{"app"}}},
	}, answering(cfg, savePhoto))

	sdk.AddTool(s, &sdk.Tool{
		Name: "view_photo", Title: "Ver foto", Annotations: readOnly,
		Description: "Shows Claude a photo already sent, to classify the piece.",
	}, visiting(cfg, viewPhoto))

	sdk.AddTool(s, &sdk.Tool{
		Name: "pending_photos", Title: "Fotos pendentes", Annotations: readOnly,
		Description: "Lists the photos sent that were never used in a piece, oldest first. Useful to continue a batch in another conversation.",
	}, answering(cfg, pendingPhotos))

	if cfg.Uploads != nil {
		sdk.AddTool(s, &sdk.Tool{
			Name: "create_upload_link", Title: "Receber fotos anexadas", Annotations: writes,
			Description: "Creates a temporary link for you to send, from the terminal, the photos the person attached to the conversation. " +
				"Takes up to 30 photos for 10 minutes, one per command, only JPEG or PNG (convert the others first): " +
				"curl -sS -F photo=@FILE URL. Each upload returns the photo_id of that photo.",
		}, answering(cfg, func(_ context.Context, v visit, _ empty) (uploadLink, error) { return cfg.Uploads.create(v.Closet) }))
	}
}

func openPhotoBox(context.Context, *sdk.CallToolRequest, empty) (*sdk.CallToolResult, any, error) {
	return text("Photo box opened. Wait for the person to pick and send the photos."), nil, nil
}

func savePhoto(_ context.Context, v visit, in photoData) (photoRef, error) {
	raw, err := base64.StdEncoding.DecodeString(in.ImageBase64)
	if err != nil {
		return photoRef{}, errBadImage
	}
	id := domain.NewPhotoID()
	return photoRef{PhotoID: id}, v.SavePhoto(id, raw)
}

func pendingPhotos(ctx context.Context, v visit, _ empty) (photoList, error) {
	ids, err := v.PendingPhotos(ctx)
	return photoList{Total: len(ids), IDs: ids}, err
}

func viewPhoto(_ context.Context, v visit, in photoRef) (*sdk.CallToolResult, any, error) {
	jpg, err := v.Photo(in.PhotoID)
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.ImageContent{Data: jpg, MIMEType: "image/jpeg"}}}, nil, err
}
