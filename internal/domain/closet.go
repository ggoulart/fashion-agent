package domain

import (
	"regexp"
	"strings"
)

var (
	ErrNoCloset  = UserError("esta conta ainda não tem um closet")
	ErrBadCloset = UserError("o endereço do closet só aceita letras minúsculas, números e hífens, e o nome não pode ficar vazio")
	ErrBadEmail  = UserError("e-mail inválido")
)

type Info struct {
	ID   int64
	Slug string
	Name string
}

type Summary struct {
	Info
	Pieces int
}

var slugFormat = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func CheckCloset(slug, name string) error {
	if !slugFormat.MatchString(slug) || len(slug) > 40 || slug == "static" || name == "" || len(name) > 200 {
		return ErrBadCloset
	}
	return nil
}

func ParseEmail(s string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(s))
	if at := strings.Index(email, "@"); at < 1 || at == len(email)-1 || strings.ContainsAny(email, " \t\n") {
		return "", ErrBadEmail
	}
	return email, nil
}
