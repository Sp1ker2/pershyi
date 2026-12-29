package game

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"pershyi/server/internal/brain"
	"pershyi/server/internal/pack"
)

var start = time.Unix(1_800_000_000, 0)

func table(t *testing.T, names ...string) *Game {
	t.Helper()
	base, err := pack.Load()
	if err != nil {
		t.Fatal(err)
	}
	joke := func() (brain.Joke, bool) {
		return brain.Joke{Text: "Прилад для тиші", Words: [4]string{"тишомір", "глушак", "мовчун", "шепотяр"}}, true
	}
	g := New(base, joke, rand.New(rand.NewPCG(3, 4)))
	for i, n := range names {
		if _, err := g.Join(n, i, n); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(start, 2); err != nil {
		t.Fatal(err)
	}
	return g
}

// ask opens an ordinary question, worth 100, and waits until it may be answered.
func ask(t *testing.T, g *Game) time.Time {
	t.Helper()
	for i, row := range g.Cells {
		if row[0].words == nil && !row[0].cat {
			if err := g.Choose(i, 0, start); err != nil {
				t.Fatal(err)
			}
			now := g.Until
			g.Tick(now)
			if g.Phase != Buzz {
				t.Fatal(g.Phase)
			}
			return now
		}
	}
	t.Fatal("no question")
	return start
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestOnlyTheFirstOneAnswers(t *testing.T) {
	g := table(t, "Мама", "Тато")
	now := ask(t, g)
	must(t, g.Press(2, now.Add(time.Second)))
	if g.Press(1, now.Add(time.Second)) == nil {
		t.Fatal("the second one was taken too")
	}
	must(t, g.Type(2, g.Cell().Answers[0], now.Add(3*time.Second)))
	if g.Player(2).Score != 100 || g.Chooser != 2 || g.Phase != Reveal {
		t.Fatal(g.Player(2).Score, g.Chooser, g.Phase)
	}
}

func TestAMistakeLetsTheOthersIn(t *testing.T) {
	g := table(t, "Мама", "Тато")
	now := ask(t, g)
	must(t, g.Press(1, now))
	must(t, g.Type(1, "абракадабра", now))
	if g.Player(1).Score != -100 || g.Phase != Buzz || g.Press(1, now) == nil {
		t.Fatal("one mistake, one try")
	}
	must(t, g.Press(2, now))
	g.Tick(g.Until) // says nothing in time
	if g.Player(2).Score != -100 || g.Phase != Reveal {
		t.Fatal(g.Player(2).Score, g.Phase)
	}
}

func TestPressingTooEarlyCostsASecond(t *testing.T) {
	g := table(t, "Мама", "Тато")
	for i, row := range g.Cells {
		if row[0].words == nil {
			must(t, g.Choose(i, 0, start))
			break
		}
	}
	must(t, g.Press(1, start))
	now := g.Until
	g.Tick(now)
	if g.Press(1, now.Add(500*time.Millisecond)) == nil {
		t.Fatal("a hasty player was let in")
	}
	must(t, g.Press(1, now.Add(1100*time.Millisecond)))
}

func TestOverruleGivesThePointsBack(t *testing.T) {
	g := table(t, "Мама", "Тато")
	now := ask(t, g)
	must(t, g.Press(1, now))
	must(t, g.Type(1, "майже правильно", now))
	must(t, g.Overrule(now))
	if g.Player(1).Score != 100 || g.Chooser != 1 || g.Phase != Reveal {
		t.Fatal(g.Player(1).Score)
	}
	must(t, g.Overrule(now))
	if g.Player(1).Score != -100 {
		t.Fatal("and back again", g.Player(1).Score)
	}
}

func TestAnAnswerSaidAloudIsJudgedByTheOthers(t *testing.T) {
	g := table(t, "Мама", "Тато", "Я")
	now := ask(t, g)
	must(t, g.Press(1, now))
	must(t, g.Say(1, now))
	if g.View(2, now).Answer == "" || g.Verdict(1, true, now) == nil {
		t.Fatal("nobody judges oneself")
	}
	must(t, g.Verdict(2, false, now))
	if g.Player(1).Score != -100 || g.Phase != Reveal {
		t.Fatal("the answer has been seen: no more tries", g.Phase)
	}
}

func TestTheAnswerIsSecret(t *testing.T) {
	g := table(t, "Мама", "Тато")
	now := ask(t, g)
	g.Cell().Answers = []string{"таємниця"}
	seen := func(me int) string {
		b, _ := json.Marshal(g.View(me, now))
		return string(b)
	}
	for me := range 3 {
		if strings.Contains(seen(me), "таємниця") {
			t.Fatal("the answer leaked")
		}
	}
	must(t, g.Skip(now))
	if !strings.Contains(seen(1), "таємниця") {
		t.Fatal("the answer is not shown")
	}
}

func TestTheWholeGame(t *testing.T) {
	g := table(t, "Мама", "Тато", "Я")
	now, met := start, map[Phase]int{}
	for step := 0; g.Phase != End; step++ {
		if step > 3000 {
			t.Fatal("the game does not end", g.Phase)
		}
		met[g.Phase]++
		now = now.Add(100 * time.Millisecond)
		switch g.Phase {
		case Board:
			for i, row := range g.Cells {
				for j, c := range row {
					if !c.Used && g.Phase == Board {
						must(t, g.Choose(i, j, now))
					}
				}
			}
		case Cat:
			must(t, g.Give(g.Chooser, g.Chooser%3+1, now))
		case Buzz:
			must(t, g.Press(1+step%3, now.Add(time.Second)))
		case Answer:
			must(t, g.Type(g.Turn, g.Cell().Answers[0], now))
		case Choice, Vote:
			for id := 1; id <= 3; id++ {
				for o := range g.Options {
					if g.Pick(id, o, now) == nil {
						break
					}
				}
			}
		case Invent:
			for id, w := range []string{"тихотрон", "цитькало", "німник"} {
				must(t, g.Type(id+1, w, now))
			}
		case Stake:
			for id := 1; id <= 3; id++ {
				must(t, g.Stake(id, 200, now))
			}
		case Final:
			for id := 1; id <= 3; id++ {
				must(t, g.Type(id, g.Theme.Questions[0].Answers[0], now))
			}
		default:
			g.Tick(g.Until)
		}
	}
	for _, phase := range []Phase{Board, Reading, Buzz, Answer, Reveal, Cat, Choice, Invent, Vote, Votes, Stake, Final, FinalEnd} {
		if met[phase] == 0 {
			t.Errorf("the phase %s never came", phase)
		}
	}
	if met[Invent] != 4 || g.Round != 2 {
		t.Error(met[Invent], g.Round)
	}
}

func TestAPhoneThatWentAwayIsNotWaitedFor(t *testing.T) {
	g := table(t, "Мама", "Тато")
	g.jokes(start)
	must(t, g.Type(1, "тихотрон", start))
	if g.Phase != Invent {
		t.Fatal(g.Phase)
	}
	g.Left(2, start)
	if g.Phase != Vote || g.Pick(1, own(g), start) == nil {
		t.Fatal("a vote for one's own word", g.Phase)
	}
}

func own(g *Game) int {
	for i, o := range g.Options {
		if o.By == 1 {
			return i
		}
	}
	return -1
}

func TestPauseStopsTheClock(t *testing.T) {
	g := table(t, "Мама", "Тато")
	now := ask(t, g)
	g.Pause(now)
	if g.Tick(now.Add(time.Hour)) || g.Press(1, now) == nil {
		t.Fatal("the game went on")
	}
	g.Pause(now.Add(time.Hour))
	if g.Until.Sub(now.Add(time.Hour)) != 15*time.Second {
		t.Fatal(g.Until.Sub(now))
	}
}

func TestPeopleComeAndGoAtAnyMoment(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 9))
	g := table(t, "А", "Б", "В")
	now := start
	for i := range 60000 {
		now = now.Add(time.Duration(r.IntN(3000)) * time.Millisecond)
		id := 1 + r.IntN(g.next+1)
		switch r.IntN(16) {
		case 0:
			if r.IntN(40) == 0 {
				g.Kick(id, now)
			}
		case 1:
			g.Join(string(rune('а'+r.IntN(30))), 1, "")
		case 2:
			g.Left(id, now)
		case 3:
			g.Start(now, 1)
		case 4, 5:
			g.Choose(r.IntN(6), r.IntN(6), now)
		case 6, 7:
			g.Press(id, now)
		case 8, 9:
			g.Type(id, "слово"+string(rune('а'+i%30)), now)
		case 10:
			g.Pick(id, r.IntN(5), now)
		case 11:
			g.Stake(id, r.IntN(900), now)
		case 12:
			g.Overrule(now)
			g.OverruleFinal(id, now)
		case 13:
			g.Say(g.Turn, now)
			g.Verdict(id, i%2 == 0, now)
			g.Give(g.Chooser, id, now)
		case 14:
			if r.IntN(5) == 0 {
				g.Pause(now)
			}
		default:
			g.Skip(now)
			g.EndRound(now)
		}
		g.Tick(now)
		g.View(id, now)
	}
}
