package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Photo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Year        int    `json:"year"`
	Technique   string `json:"technique"`
	Condition   int    `json:"condition"`
	Context     int    `json:"context"`
	PeopleKnown bool   `json:"peopleKnown"`
	Digitized   bool   `json:"digitized"`
}

type Item struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Score  int    `json:"score"`
}

type Result struct {
	Agente string   `json:"agente"`
	Total  int      `json:"total"`
	Score  int      `json:"score"`
	Alerts int      `json:"alerts"`
	Slots  int      `json:"slots"`
	Items  []Item   `json:"items"`
	Notes  []string `json:"notes"`
	Wall   []string `json:"wall"`
}

var Demo = []Photo{
	{"retrato-avo", "Grandmother's studio portrait", 1948, "gelatin silver", 4, 5, true, true},
	{"porto-1962", "Harbour workers at dawn", 1962, "gelatin silver", 3, 4, false, true},
	{"rua-1910", "Main street, glass negative", 1910, "glass negative", 2, 5, false, false},
	{"familia-praia", "Family at the beach", 1971, "colour print", 4, 3, true, true},
	{"casamento", "Wedding group, hand-coloured", 1955, "hand-coloured", 3, 5, true, false},
	{"fabrica", "Factory floor panorama", 1936, "gelatin silver", 2, 3, false, false},
	{"escola-1988", "School class photo", 1988, "colour print", 5, 4, true, true},
	{"tintype", "Tintype of two brothers", 1892, "tintype", 3, 2, false, false},
}

type strs struct {
	condition, context, peopleYes, peopleNo, digYes, digNo string
	wall, fragile, caption, span, advice                   string
}

func langStrs(lang string) strs {
	switch lang {
	case "pt":
		return strs{"estado", "contexto", "pessoas identificadas", "pessoas não identificadas",
			"digitalizada", "não digitalizada",
			"Parede da exposição (%d de %d espaços): %s.",
			"Prioridade de conservação: %s (%d) está frágil e não digitalizada — digitalize antes de manusear de novo.",
			"Legenda sugerida: “%s, %d, %s.”",
			"O acervo cobre %d–%d, com %d técnicas distintas.",
			"Exponha cópias dos originais mais frágeis e guarde os originais longe de luz e umidade."}
	case "es":
		return strs{"estado", "contexto", "personas identificadas", "personas no identificadas",
			"digitalizada", "sin digitalizar",
			"Pared de la exposición (%d de %d huecos): %s.",
			"Prioridad de conservación: %s (%d) está frágil y sin digitalizar: digitalízala antes de volver a manipularla.",
			"Pie sugerido: «%s, %d, %s».",
			"La colección abarca %d–%d, con %d técnicas distintas.",
			"Expón copias de los originales más frágiles y guarda los originales lejos de luz y humedad."}
	default:
		return strs{"condition", "context", "people identified", "people unidentified",
			"digitised", "not digitised",
			"Exhibition wall (%d of %d slots): %s.",
			"Conservation priority: %s (%d) is fragile and not digitised — digitise before handling again.",
			"Suggested caption: “%s, %d, %s.”",
			"The collection spans %d–%d across %d distinct techniques.",
			"Exhibit copies of the most fragile originals and store originals away from light and damp."}
	}
}

func clamp05(v int) int {
	if v < 0 {
		return 0
	}
	if v > 5 {
		return 5
	}
	return v
}

// ScorePhoto: condition 30 + context 30 + people 15 + digitised 10 + rarity 15.
func ScorePhoto(p Photo) int {
	s := clamp05(p.Condition)*6 + clamp05(p.Context)*6
	if p.PeopleKnown {
		s += 15
	}
	if p.Digitized {
		s += 10
	}
	switch {
	case p.Year > 0 && p.Year < 1900:
		s += 15
	case p.Year < 1930:
		s += 12
	case p.Year < 1960:
		s += 8
	case p.Year < 1990:
		s += 4
	}
	if s > 100 {
		s = 100
	}
	return s
}

func parseInput(data []byte) (int, []Photo, error) {
	var arr []Photo
	if err := json.Unmarshal(data, &arr); err == nil {
		if len(arr) == 0 {
			return 0, nil, fmt.Errorf("no photographs given")
		}
		return 5, arr, nil
	}
	var obj struct {
		Slots  int     `json:"slots"`
		Photos []Photo `json:"photos"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return 0, nil, fmt.Errorf("expected a JSON array of photographs or {slots, photos}")
	}
	if len(obj.Photos) == 0 {
		return 0, nil, fmt.Errorf("no photographs given")
	}
	if obj.Slots <= 0 {
		obj.Slots = 5
	}
	return obj.Slots, obj.Photos, nil
}

func validate(photos []Photo) error {
	for i, p := range photos {
		if strings.TrimSpace(p.Title) == "" {
			return fmt.Errorf("photo %d: missing title", i)
		}
	}
	return nil
}

// Curate picks a varied exhibition wall and conservation priorities.
func Curate(slots int, photos []Photo, lang string) (Result, error) {
	if err := validate(photos); err != nil {
		return Result{}, err
	}
	if slots <= 0 {
		slots = 5
	}
	t := langStrs(lang)
	type scored struct {
		p     Photo
		score int
	}
	all := make([]scored, len(photos))
	for i, p := range photos {
		all[i] = scored{p, ScorePhoto(p)}
	}
	// Greedy wall: score + bonus for a new technique/decade.
	pool := append([]scored(nil), all...)
	techs := map[string]bool{}
	decades := map[int]bool{}
	var wall []scored
	for len(wall) < slots && len(pool) > 0 {
		best := 0
		bestGain := -1
		for i, c := range pool {
			gain := c.score
			if !techs[c.p.Technique] {
				gain += 12
			}
			if !decades[c.p.Year/10] {
				gain += 8
			}
			if gain > bestGain || (gain == bestGain && c.p.Title < pool[best].p.Title) {
				best, bestGain = i, gain
			}
		}
		c := pool[best]
		pool = append(pool[:best], pool[best+1:]...)
		techs[c.p.Technique] = true
		decades[c.p.Year/10] = true
		wall = append(wall, c)
	}
	items := make([]Item, 0, len(wall))
	wallTitles := make([]string, 0, len(wall))
	sum := 0
	for _, c := range wall {
		sum += c.score
		wallTitles = append(wallTitles, c.p.Title)
		people := t.peopleNo
		if c.p.PeopleKnown {
			people = t.peopleYes
		}
		dig := t.digNo
		if c.p.Digitized {
			dig = t.digYes
		}
		items = append(items, Item{
			ID: c.p.ID, Score: c.score,
			Title: fmt.Sprintf("%s (%d)", c.p.Title, c.p.Year),
			Detail: fmt.Sprintf("%s · %s %d/5 · %s %d/5 · %s · %s",
				c.p.Technique, t.condition, clamp05(c.p.Condition),
				t.context, clamp05(c.p.Context), people, dig),
		})
	}
	var fragile []Photo
	techSet := map[string]bool{}
	minY, maxY := 0, 0
	for _, p := range photos {
		techSet[p.Technique] = true
		if p.Year > 0 && (minY == 0 || p.Year < minY) {
			minY = p.Year
		}
		if p.Year > maxY {
			maxY = p.Year
		}
		if clamp05(p.Condition) <= 2 && !p.Digitized {
			fragile = append(fragile, p)
		}
	}
	sort.Slice(fragile, func(i, j int) bool { return fragile[i].Year < fragile[j].Year })
	notes := []string{fmt.Sprintf(t.wall, len(wall), slots, strings.Join(wallTitles, "; "))}
	for _, p := range fragile {
		notes = append(notes, fmt.Sprintf(t.fragile, p.Title, p.Year))
	}
	if len(wall) > 0 {
		top := wall[0].p
		notes = append(notes, fmt.Sprintf(t.caption, top.Title, top.Year, top.Technique))
	}
	notes = append(notes, fmt.Sprintf(t.span, minY, maxY, len(techSet)), t.advice)
	avg := 0
	if len(wall) > 0 {
		avg = sum / len(wall)
	}
	return Result{
		Agente: "ara1320", Total: len(photos), Score: avg,
		Alerts: len(fragile), Slots: slots, Items: items,
		Notes: notes, Wall: wallTitles,
	}, nil
}

func CurateJSON(data []byte, lang string) (Result, error) {
	slots, photos, err := parseInput(data)
	if err != nil {
		return Result{}, err
	}
	return Curate(slots, photos, lang)
}
