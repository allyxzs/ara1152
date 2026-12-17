package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	r := Demo()
	if r.Entries != 5 || r.MoodAvg != 4.2 || r.SleepAvg != 6.8 || r.PainAvg != 2.8 || r.MoodTrend != 2 {
		t.Fatalf("demo inesperada: %+v", r)
	}
}
func TestFlags(t *testing.T) {
	r := Analyze(Diary{Entries: []Entry{{"2026-12-10", 2, 5, 2, 8}, {"2026-12-11", 2, 5, 2, 9}}})
	if len(r.Flags) != 2 {
		t.Fatalf("esperava 2 flags: %v", r.Flags)
	}
}
func TestEmpty(t *testing.T) {
	if len(Analyze(Diary{}).Flags) != 1 {
		t.Fatal("diário vazio deve sinalizar")
	}
}
func TestGrafico(t *testing.T) {
	if Grafico() != Grafico() || !strings.Contains(Grafico(), "mood") {
		t.Fatal("grafico não determinístico")
	}
}
func TestTrilingue(t *testing.T) {
	for _, s := range []string{"Senior Diary", "Diário de Idosos", "Diario de Mayores", "localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pagina, s) {
			t.Fatalf("página sem %q", s)
		}
	}
	for _, k := range []string{"title", "subtitle", "demo", "run", "score", "result", "items", "privacy", "disclaimer", "language", "loading", "error", "footer"} {
		if c := strings.Count(pagina, `"`+k+`":`); c != 3 {
			t.Fatalf("chave %s aparece %d vezes, esperava 3", k, c)
		}
	}
}
func TestReadmes(t *testing.T) {
	en, _ := os.ReadFile("README.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("README sem links trilíngues")
	}
	pt, _ := os.ReadFile("README.pt-BR.md")
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(pt), "não substitui") || !strings.Contains(string(es), "no sustituye") {
		t.Fatal("ressalva de saúde ausente")
	}
}
