package mcp

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	usage struct {
		Days int64  `json:"usos" jsonschema:"em quantos dias o uso foi registrado"`
		Last string `json:"ultimo_uso" jsonschema:"último dia registrado, como 2026-12-24; vazio se não há registro"`
	}
	woreInput struct {
		Day    string  `json:"dia" jsonschema:"a data em que a pessoa usou, como 2026-12-24"`
		Look   int64   `json:"look,omitempty" jsonschema:"número do look salvo, se foi um"`
		Pieces []int64 `json:"pecas,omitempty" jsonschema:"números das peças usadas; pode faltar se o look foi usado sem trocas. Se houve troca, envie a lista completa do que foi usado"`
	}
	wore struct {
		Day    string      `json:"dia"`
		Look   int64       `json:"look,omitempty"`
		Pieces []lookPiece `json:"pecas"`
	}
	wearRef struct {
		Day    string  `json:"dia" jsonschema:"a data do registro errado, como 2026-12-24"`
		Pieces []int64 `json:"pecas" jsonschema:"números das peças que não foram usadas nesse dia"`
	}
)

const usageRule = `usos e ultimo_uso vêm do que a pessoa contou: 0 quer dizer sem registro, não que nunca usou. Ao sugerir, evite repetir o que ela usou nos últimos dias.`

func addWearTools(s *sdk.Server, cfg Config) {
	sdk.AddTool(s, &sdk.Tool{
		Name: "registrar_uso", Title: "Registrar uso", Annotations: writes,
		Description: "Anota o que a pessoa vestiu em um dia: um look salvo, peças soltas, ou um look com trocas. Use quando ela contar o que usou, não quando você só sugeriu. " +
			"Se houver dúvida sobre qual é a peça ou o dia, pergunte antes. Repetir o mesmo dia não conta em dobro.",
	}, answering(cfg, recordWear))

	sdk.AddTool(s, &sdk.Tool{
		Name: "remover_uso", Title: "Remover uso", Annotations: removes,
		Description: "Apaga um uso registrado por engano. As peças e os looks não mudam. desfazer não vale aqui: para voltar atrás, registre de novo.",
	}, answering(cfg, func(ctx context.Context, v visit, in wearRef) (wearRef, error) {
		return in, v.DidNotWear(ctx, in.Day, in.Pieces)
	}))
}

func recordWear(ctx context.Context, v visit, in woreInput) (wore, error) {
	out := wore{Day: in.Day, Look: in.Look, Pieces: []lookPiece{}}
	worn, err := v.Wore(ctx, domain.Wear(in))
	for _, p := range worn {
		out.Pieces = append(out.Pieces, lookPiece{p.ID, p.Name})
	}
	return out, err
}
