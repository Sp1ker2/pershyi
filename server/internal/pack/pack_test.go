package pack

import (
	"archive/zip"
	"bytes"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestRight(t *testing.T) {
	for _, c := range []struct {
		typed string
		right []string
		want  bool
	}{
		{"буряк", []string{"Буряк"}, true},
		{"Бурак", []string{"Буряк"}, true},
		{"це князь володимир", []string{"Володимир"}, true},
		{"шевченко", []string{"Тарас Шевченко", "Шевченко"}, true},
		{"тарас шевчинко", []string{"Тарас Шевченко"}, true},
		{"Киев", []string{"Київ"}, true},
		{"кит", []string{"Кіт"}, true},
		{"57", []string{"56"}, false},
		{"5", []string{"56"}, false},
		{"рим", []string{"Крим"}, false},
		{"ні", []string{"Так"}, false},
		{"Австрія", []string{"Австралія"}, true}, // the price of forgiving: the laptop can overrule
		{"", []string{"Ніл"}, false},
		{"не париж", []string{"Париж"}, false},
		{"карась і щука і окунь і лящ", []string{"Щука"}, false},
	} {
		if got := Right(c.typed, c.right); got != c.want {
			t.Errorf("%q for %v: %v", c.typed, c.right, got)
		}
	}
}

func TestOwnQuestionsAreWhole(t *testing.T) {
	b, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(1, 1))
	if len(b.Themes) < 50 || len(b.Finals) < 10 {
		t.Fatalf("%d themes, %d finals", len(b.Themes), len(b.Finals))
	}
	for _, theme := range append(b.made(r), b.Themes...) {
		if len(theme.Questions) != Rows {
			t.Errorf("%s: %d", theme.Name, len(theme.Questions))
		}
		for _, q := range theme.Questions {
			if !Right(q.Answers[0], q.Answers) {
				t.Errorf("%s: its own answer %v is wrong", q.Text, q.Answers)
			}
		}
	}
}

func TestThemesDoNotRepeatUntilAllArePlayed(t *testing.T) {
	b, _ := Load()
	r, seen, met := rand.New(rand.NewPCG(1, 1)), map[string]bool{}, map[string]int{}
	for range 30 {
		got := b.Pick(5, nil, seen, r)
		if len(got) != 5 {
			t.Fatalf("%d themes", len(got))
		}
		for _, x := range got {
			met[x.Name]++
		}
	}
	for name, n := range met {
		if n > 4 {
			t.Errorf("%s came %d times in 30 rounds", name, n)
		}
	}
}

func TestReadSaysWhatIsWrong(t *testing.T) {
	for _, bad := range []string{"питання = відповідь", "# Тема\nпитання без відповіді", "# Тема\nа = б"} {
		if _, err := Read(bad); err == nil {
			t.Errorf("%q was taken", bad)
		}
	}
	p, err := Read("# Дім\n" + strings.Repeat("E = mc² = так / ага\n", 6) + "# Кінець | фінал\nх = у")
	if err != nil || len(p.Themes) != 1 || len(p.Finals) != 1 || p.Themes[0].Questions[0].Text != "E = mc²" {
		t.Fatal(p, err)
	}
}

func siq(t *testing.T, xml string) []byte {
	var file bytes.Buffer
	z := zip.NewWriter(&file)
	w, _ := z.Create("content.xml")
	w.Write([]byte(xml))
	if z.Close() != nil {
		t.Fatal()
	}
	return file.Bytes()
}

func TestReadSIQ(t *testing.T) {
	old := `<question price="100"><scenario><atom>Два плюс два</atom></scenario><right><answer>Чотири</answer></right></question>`
	new := `<question price="100"><params><param name="question" type="content"><item>Два плюс два</item></param></params><right><answer>4</answer></right></question>`
	picture := `<question><scenario><atom type="image">@1.jpg</atom></scenario><right><answer>Кіт</answer></right></question>`
	p, err := ReadSIQ(siq(t, `<?xml version="1.0" encoding="utf-8"?><package xmlns="http://vladimirkhil.com/ygpackage3.0.xsd"><rounds><round><themes>
		<theme name="Стара"><questions>`+strings.Repeat(old, 5)+`</questions></theme>
		<theme name="Нова"><questions>`+strings.Repeat(new, 7)+`</questions></theme>
		<theme name="Картинки"><questions>`+strings.Repeat(picture, 6)+`</questions></theme></themes></round></rounds></package>`))
	if err != nil || len(p.Themes) != 2 || len(p.Themes[0].Questions) != 5 || len(p.Themes[1].Questions) != 6 {
		t.Fatal(p, err)
	}
	if _, err := ReadSIQ([]byte("not a zip")); err == nil {
		t.Error("rubbish was taken")
	}
}
