// Package pack keeps the questions and makes boards of them.
package pack

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

// Rows is how many questions a theme has: 100, 200 … 600.
const Rows = 6

type Question struct {
	Text    string
	Answers []string // the first one is shown, the others are also right
	Flag    string   // a country code: the question is a picture of the flag
}

type Theme struct {
	Name      string
	Questions []Question
}

type Pack struct {
	Themes, Finals []Theme
}

//go:embed own.txt
var own string

//go:embed facts.json
var facts []byte

// Read understands the format of own.txt: "# Theme", then "question = answer / another".
// A theme for the final has "| фінал" after its name and one question.
func Read(text string) (Pack, error) {
	var p Pack
	var now *Theme
	final := false
	finish := func() error {
		if now == nil {
			return nil
		}
		need := Rows
		if final {
			need = 1
		}
		if len(now.Questions) < need {
			return fmt.Errorf("у темі «%s» питань %d, а треба %d", now.Name, len(now.Questions), need)
		}
		now.Questions = now.Questions[:need]
		if final {
			p.Finals = append(p.Finals, *now)
		} else {
			p.Themes = append(p.Themes, *now)
		}
		return nil
	}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if line == "" {
			continue
		}
		if name, ok := strings.CutPrefix(line, "#"); ok {
			if err := finish(); err != nil {
				return p, err
			}
			name, mark, _ := strings.Cut(name, "|")
			final = strings.TrimSpace(mark) == "фінал"
			now = &Theme{Name: cut(strings.TrimSpace(name), 40)}
			continue
		}
		at := strings.LastIndex(line, "=")
		if now == nil || at <= 0 || strings.TrimSpace(line[at+1:]) == "" {
			return p, fmt.Errorf("рядок %d: треба «питання = відповідь» під рядком «# Тема»", i+1)
		}
		q := Question{Text: cut(strings.TrimSpace(line[:at]), 300)}
		for _, a := range strings.Split(line[at+1:], " / ") {
			if a = cut(strings.TrimSpace(a), 80); a != "" {
				q.Answers = append(q.Answers, a)
			}
		}
		now.Questions = append(now.Questions, q)
	}
	return p, finish()
}

func cut(s string, size int) string {
	if r := []rune(s); len(r) > size {
		return string(r[:size])
	}
	return s
}

type fact struct {
	name, about, code string
}

func (f *fact) UnmarshalJSON(b []byte) error {
	var n int
	return json.Unmarshal(b, &[]any{&f.name, &f.about, &f.code, &n})
}

// Base is the questions that come with the game.
type Base struct {
	Pack
	facts map[string][]fact
}

func Load() (*Base, error) {
	p, err := Read(own)
	if err != nil {
		return nil, err
	}
	b := &Base{Pack: p}
	return b, json.Unmarshal(facts, &b.facts)
}

// steps takes six facts, from the famous ones to the rare ones.
func steps(list []fact, r *rand.Rand, make func(fact) Question) []Question {
	out, part := []Question{}, len(list)/Rows
	for i := range Rows {
		out = append(out, make(list[i*part+r.IntN(part)]))
	}
	return out
}

func (b *Base) made(r *rand.Rand) []Theme {
	countries := b.facts["countries"][:120]
	who := func(name string) []string {
		parts := strings.Fields(name)
		return []string{name, parts[len(parts)-1]}
	}
	return []Theme{
		{"Столиці світу", steps(countries, r, func(f fact) Question {
			return Question{Text: "Столиця країни: " + f.name, Answers: []string{f.about}}
		})},
		{"Чий це прапор?", steps(countries, r, func(f fact) Question {
			return Question{Text: "Прапор якої країни на екрані?", Answers: country(f.name), Flag: f.code}
		})},
		{"Де ця столиця?", steps(countries, r, func(f fact) Question {
			return Question{Text: f.about + " — столиця якої країни?", Answers: country(f.name)}
		})},
		{"Хімічні знаки", steps(b.facts["elements"][:60], r, func(f fact) Question {
			return Question{Text: "Який елемент позначають " + f.code + "?", Answers: append([]string{f.name}, elements[f.code]...)}
		})},
		{"Хто автор книжки?", steps(b.facts["books"][:90], r, func(f fact) Question {
			return Question{Text: "Хто написав «" + f.name + "»?", Answers: who(f.about)}
		})},
		{"Чия це картина?", steps(b.facts["paintings"][:60], r, func(f fact) Question {
			return Question{Text: "Хто намалював картину «" + f.name + "»?", Answers: who(f.about)}
		})},
	}
}

// elements have two names in Ukrainian: the old one and the one from school books.
var elements = map[string][]string{
	"H": {"гідроген"}, "C": {"карбон"}, "N": {"нітроген"}, "O": {"оксиген"}, "F": {"флуор"}, "Si": {"силіцій", "кремній"},
	"S": {"сульфур", "сірка"}, "Fe": {"ферум", "залізо"}, "Cu": {"купрум", "мідь"}, "Ag": {"аргентум", "срібло"}, "Sn": {"станум", "олово"},
	"Mn": {"манган", "марганець"}, "Ni": {"нікол", "нікель"}, "As": {"арсен", "миш’як"}, "Br": {"бром"}, "I": {"йод", "іод"},
	"Sb": {"стибій", "сурма"}, "Bi": {"вісмут", "бісмут"}, "Au": {"аурум", "золото"}, "Hg": {"меркурій", "ртуть"}, "Pb": {"плюмбум", "свинець"},
}

var short = map[string][]string{
	"US": {"США", "Америка", "Штати"}, "GB": {"Британія", "Англія"}, "CN": {"Китай", "КНР"}, "AE": {"ОАЕ", "Емірати"},
	"CZ": {"Чехія"}, "NL": {"Голландія", "Нідерланди"}, "CD": {"ДР Конго", "Конго"}, "KP": {"КНДР", "Північна Корея"},
	"KR": {"Південна Корея", "Корея"}, "ZA": {"ПАР", "Південна Африка"}, "CF": {"ЦАР"}, "SA": {"Саудівська Аравія", "Аравія"},
}

func country(name string) []string {
	for _, list := range short {
		if list[0] == name || slices.Contains(list, name) {
			return append([]string{name}, list...)
		}
	}
	switch name {
	case "Сполучені Штати Америки":
		return append([]string{name}, short["US"]...)
	case "Велика Британія", "Сполучене Королівство":
		return append([]string{name}, short["GB"]...)
	case "Китайська Народна Республіка":
		return append([]string{name}, short["CN"]...)
	case "Об’єднані Арабські Емірати":
		return append([]string{name}, short["AE"]...)
	case "Демократична Республіка Конго":
		return append([]string{name}, short["CD"]...)
	case "Корейська Народно-Демократична Республіка":
		return append([]string{name}, short["KP"]...)
	case "Республіка Корея":
		return append([]string{name}, short["KR"]...)
	case "Південно-Африканська Республіка":
		return append([]string{name}, short["ZA"]...)
	}
	return []string{name}
}

// Pick returns n themes: the player's own ones first, then themes not seen lately.
func (b *Base) Pick(n int, mine []Theme, seen map[string]bool, r *rand.Rand) []Theme {
	out := []Theme{}
	take := func(list []Theme, most int) {
		list = slices.Clone(list)
		r.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
		for _, t := range list {
			if len(out) < n && most > 0 && !seen[t.Name] {
				out, seen[t.Name], most = append(out, t), true, most-1
			}
		}
	}
	take(mine, n)
	take(b.made(r), 1)
	take(b.Themes, n)
	if len(out) < n { // everything has been played: begin again
		for _, t := range b.Themes {
			delete(seen, t.Name)
		}
		for _, t := range out {
			seen[t.Name] = true
		}
		take(b.Themes, n)
	}
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func (b *Base) Final(mine []Theme, seen map[string]bool, r *rand.Rand) Theme {
	for _, list := range [][]Theme{mine, b.Finals} {
		fresh := slices.DeleteFunc(slices.Clone(list), func(t Theme) bool { return seen["фінал "+t.Name] })
		if len(fresh) > 0 {
			t := fresh[r.IntN(len(fresh))]
			seen["фінал "+t.Name] = true
			return t
		}
	}
	return b.Finals[r.IntN(len(b.Finals))]
}
