package domain

import (
	"regexp"
	"strings"
)

var (
	ErrNoCloset  = UserError("esta conta ainda não tem um closet")
	ErrBadCloset = UserError("o endereço do closet só aceita letras minúsculas, números e hífens, e o nome não pode ficar vazio")
	ErrBadTemp   = UserError("a temperatura só de camiseta precisa ser de 5 a 35 °C")
	ErrBadFamily = UserError("o nome da família é longo demais")
	ErrBadEmail  = UserError("e-mail inválido")
)

type Info struct {
	ID   int64
	Slug string
	Name string
	// TshirtTemp is the lowest °C at which a T-shirt alone is enough; 0 if unknown.
	TshirtTemp int64
	Family     string // empty if the closet is in none
}

// MaySee is about the site only: an agent never leaves its own closet.
func (i Info) MaySee(other Info) bool {
	return i.ID == other.ID || i.Family != "" && i.Family == other.Family
}

type Summary struct {
	Info
	Pieces int
}

var slugFormat = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func CheckCloset(slug, name string) error {
	if !slugFormat.MatchString(slug) || len(slug) > 40 || slug == "static" || slug == "api" || name == "" || len(name) > 200 {
		return ErrBadCloset
	}
	return nil
}

func CheckTshirtTemp(degrees int64) error {
	if degrees < 5 || degrees > 35 {
		return ErrBadTemp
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
