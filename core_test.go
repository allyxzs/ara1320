package main

import (
	"encoding/json"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestScorePhoto(t *testing.T) {
	perfect := Photo{Title: "X", Year: 1890, Condition: 5, Context: 5, PeopleKnown: true, Digitized: true}
	if got := ScorePhoto(perfect); got != 100 {
		t.Fatalf("perfect = %d, want 100", got)
	}
	weak := Photo{Title: "Y", Year: 2005, Condition: 1, Context: 0}
	if got := ScorePhoto(weak); got > 10 {
		t.Fatalf("weak = %d, want <=10", got)
	}
}

func TestDemoDeterministicAndWall(t *testing.T) {
	a, err := Curate(5, Demo, "en")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Curate(5, Demo, "en")
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if string(ja) != string(jb) {
		t.Fatal("demo not deterministic")
	}
	if a.Total != 8 || len(a.Items) != 5 {
		t.Fatalf("total/items = %d/%d", a.Total, len(a.Items))
	}
	if a.Alerts != 2 {
		t.Fatalf("alerts = %d, want 2 fragile undigitised", a.Alerts)
	}
	techs := map[string]bool{}
	for _, it := range a.Items {
		techs[strings.Split(it.Detail, " · ")[0]] = true
	}
	if len(techs) < 4 {
		t.Fatalf("wall lacks technique variety: %v", techs)
	}
}

func TestLanguages(t *testing.T) {
	pt, _ := Curate(5, Demo, "pt")
	if !strings.Contains(strings.Join(pt.Notes, " "), "conservação") {
		t.Fatalf("pt notes: %v", pt.Notes)
	}
	es, _ := Curate(5, Demo, "es")
	if !strings.Contains(es.Items[0].Detail, "estado") {
		t.Fatalf("es detail: %s", es.Items[0].Detail)
	}
}

func TestValidationAndInputForms(t *testing.T) {
	if _, err := CurateJSON([]byte("[]"), "en"); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := CurateJSON([]byte(`[{"year":1900}]`), "en"); err == nil {
		t.Fatal("title-less should fail")
	}
	r, err := CurateJSON([]byte(`{"slots":2,"photos":[{"title":"A","year":1900,"technique":"tintype","condition":3,"context":3},{"title":"B","year":1950,"technique":"gelatin silver","condition":4,"context":4},{"title":"C","year":1970,"technique":"colour print","condition":5,"context":5}]}`), "en")
	if err != nil || len(r.Items) != 2 {
		t.Fatalf("slots form: %v %+v", err, r)
	}
}

func TestGraficoDeterministic(t *testing.T) {
	s := GraficoSVG()
	if s != GraficoSVG() || !strings.Contains(s, "<svg") {
		t.Fatal("chart not deterministic svg")
	}
}

func TestI18nKeysEqual(t *testing.T) {
	re := regexp.MustCompile(`(?s)const I18N = (\{.*?\});\nlet lang`)
	m := re.FindStringSubmatch(Pagina)
	if m == nil {
		t.Fatal("I18N dictionary not found")
	}
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dicts); err != nil {
		t.Fatal(err)
	}
	keys := func(lang string) []string {
		var ks []string
		for k, v := range dicts[lang] {
			if v == "" {
				t.Fatalf("empty %s.%s", lang, k)
			}
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return ks
	}
	en, pt, es := keys("en"), keys("pt"), keys("es")
	if strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("keys differ en=%v pt=%v es=%v", en, pt, es)
	}
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage.getItem('ara1320-lang') || 'en'",
		"localStorage.setItem('ara1320-lang'", `<html lang="en">`} {
		if !strings.Contains(Pagina, frag) {
			t.Fatalf("page missing %s", frag)
		}
	}
}

func TestReadmesCrossLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(data)
		for _, frag := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(s, frag) {
				t.Fatalf("%s missing %s", f, frag)
			}
		}
	}
}
