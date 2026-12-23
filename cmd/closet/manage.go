package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/mcp"
	"github.com/ggoulart/fashion-agent/internal/outbound/sqlite"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

const usage = `usage:
  closet                              serve the site and the agent's endpoint
  closet list                         list the closets
  closet create ADDRESS NAME          create an empty closet
  closet rename ADDRESS ADDRESS NAME  change a closet's address and name
  closet tshirt ADDRESS DEGREES       set the lowest °C at which a T-shirt is enough
  closet family ADDRESS NAME          put a closet in a family, whose closets see each other on the site ("" takes it out)
  closet assign EMAIL ADDRESS         choose the closet a user's agent opens`

func manage(out io.Writer, dataDir string, args []string) error {
	want := map[string]int{"list": 1, "create": 3, "rename": 4, "tshirt": 3, "family": 3, "assign": 3}[args[0]]
	if want != len(args) {
		return errors.New(usage)
	}
	db, err := sqlite.Open(dataDir + "/closet.db")
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, closets := context.Background(), usecase.NewClosets(db, nil)
	switch args[0] {
	case "create":
		err = closets.Create(ctx, args[1], args[2])
	case "rename":
		err = closets.Rename(ctx, args[1], args[2], args[3])
	case "tshirt":
		var degrees int64
		if degrees, err = strconv.ParseInt(args[2], 10, 64); err == nil {
			err = closets.SetTshirtTemp(ctx, args[1], degrees)
		}
	case "family":
		err = closets.SetFamily(ctx, args[1], args[2])
	case "assign":
		err = closets.Assign(ctx, args[1], args[2])
	}
	if err != nil {
		return err
	}
	all, err := closets.List(ctx)
	for _, c := range all {
		fmt.Fprintf(out, "/%s\t%s\t%s\n", c.Slug, c.Name, c.Family)
	}
	return err
}

func giveLocalAccess(ctx context.Context, closets *usecase.Closets) error {
	if _, err := closets.Of(ctx, mcp.LocalAccount); !errors.Is(err, domain.ErrNoCloset) {
		return err
	}
	all, err := closets.List(ctx)
	if err != nil {
		return err
	}
	slug := "local"
	if len(all) > 0 {
		slug = all[0].Slug
	} else if err := closets.Create(ctx, slug, "Closet"); err != nil {
		return err
	}
	return closets.Assign(ctx, mcp.LocalAccount, slug)
}
