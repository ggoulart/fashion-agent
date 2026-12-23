package mcp

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestAddInputIsCleaned(t *testing.T) {
	p, err := addInput{
		Name: "  Calça\n reta ", Type: " calça", Colors: []string{" azul  claro, preto", "", "élégant;x/y"}, Link: " https://a.example/x ",
		Details: map[string]string{" material ": " 100%  algodão", " ": "x"},
	}.piece()
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%s|%s|%q|%s|%v", p.Name, p.Type, p.Colors, p.Link, p.Details); got != `Calça reta|Calça|["Azul claro" "Preto" "Élégant" "X" "Y"]|https://a.example/x|map[Material:100% algodão]` {
		t.Errorf("got %s", got)
	}
}

func TestEditInputTellsClearedFromNotSent(t *testing.T) {
	kind, empty := " bota ", " "
	e, err := editInput{Type: &kind, Brand: &empty, Colors: []string{}, Details: map[string]string{"cano": " "}}.edit()
	if err != nil {
		t.Fatal(err)
	}
	if *e.Type != "Bota" || *e.Brand != "" || e.Colors == nil || len(e.Colors) != 0 {
		t.Errorf("sent fields: %+v", e)
	}
	if v, ok := e.Details["Cano"]; !ok || v != "" {
		t.Errorf("details = %v", e.Details)
	}
	if e.Name != nil || e.Doubt != nil || e.Link != nil || e.LinkText != nil || e.Weathers != nil || e.Occasions != nil {
		t.Errorf("fields that were not sent: %+v", e)
	}
}

func TestLongTextIsRefused(t *testing.T) {
	long := strings.Repeat("ã", maxText+1)
	for name, in := range map[string]addInput{
		"name": {Name: long}, "color": {Colors: []string{long}}, "label": {Details: map[string]string{long: "x"}}, "value": {Details: map[string]string{"x": long}},
	} {
		if _, err := in.piece(); !errors.Is(err, errTextTooLong) {
			t.Errorf("add %s: %v", name, err)
		}
	}
	if _, err := (editInput{LinkText: &long}).edit(); !errors.Is(err, errTextTooLong) {
		t.Errorf("edit: %v", err)
	}
	if _, err := (addInput{Name: long[2:]}).piece(); err != nil {
		t.Errorf("at the limit: %v", err)
	}
}

func TestHistoryLimit(t *testing.T) {
	for sent, want := range map[int]int{-1: 20, 0: 20, 5: 5, 100: 100, 1000: 100} {
		if got := (historyInput{Limit: sent}).limit(); got != want {
			t.Errorf("%d became %d, want %d", sent, got, want)
		}
	}
}
