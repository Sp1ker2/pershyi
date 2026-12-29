// Package game holds the rules: who may press, who answers, who gets the points.
// It knows nothing about the network. Time comes from outside, so tests need no waiting.
package game

import (
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"pershyi/server/internal/brain"
	"pershyi/server/internal/pack"
)

type Phase string

const (
	Lobby    Phase = "lobby"
	Board    Phase = "board"    // the chooser takes a question
	Reading  Phase = "reading"  // the question is on the screen, pressing is too early
	Buzz     Phase = "buzz"     // who is first?
	Answer   Phase = "answer"   // one player types
	Said     Phase = "said"     // the answer was said aloud, the others judge it
	Reveal   Phase = "reveal"   // the right answer
	Cat      Phase = "cat"      // a cat in a bag: the question must be given away
	Choice   Phase = "choice"   // everybody picks one of the network's words
	Invent   Phase = "invent"   // everybody makes up a word
	Vote     Phase = "vote"     // which word is the network's?
	Votes    Phase = "votes"    // whose word was whose
	Stake    Phase = "stake"    // the final: how much to risk
	Final    Phase = "final"    // everybody answers
	FinalEnd Phase = "finalEnd" // answers and stakes
	End      Phase = "end"
)

const (
	MaxPlayers = 8
	Themes     = 6
	NoLimit    = 24 * time.Hour
	Neural     = "Шлакоблокунь"
	early      = time.Second // how long a hasty player waits
)

var (
	ErrFull  = errors.New("у кімнаті вже вісім гравців")
	ErrName  = errors.New("напишіть ім’я")
	ErrTaken = errors.New("таке ім’я вже є")
	ErrNot   = errors.New("зараз цього робити не можна")
)

type Player struct {
	ID     int
	Name   string
	Face   int
	Score  int
	Online bool
	Token  string

	out     bool      // has already been wrong in this question
	wait    time.Time // pressed too early
	text    string    // the invented word or the final answer
	pick    int       // the chosen option, -1 while there is none
	stake   int
	done    bool
	right   bool
	Gain    int // what the last question brought
	Correct int
	Wrong   int
	Fast    time.Duration // the best reaction
}

type Cell struct {
	pack.Question
	Value int
	Used  bool
	cat   bool
	words []string // the network's options
	right int
}

type Option struct {
	Text  string
	By    int // 0 is the network
	Votes []int
}

type Maker func() (brain.Joke, bool)

type Game struct {
	Phase   Phase
	Until   time.Time
	Paused  time.Duration // what was left on the clock; 0 when the game runs
	Players []*Player
	Rounds  int
	Round   int
	Names   []string
	Cells   [][]Cell
	Chooser int
	At      [2]int
	Turn    int // who answers now
	Typed   string
	Good    bool
	Judged  bool // an answer was given to the current question
	Opened  time.Time
	left    time.Duration // of pressing time, while somebody answers
	Joke    string
	Options []Option
	Jokes   int // which one of the round it is
	Theme   pack.Theme
	Mine    pack.Pack
	Seen    map[string]bool
	base    *pack.Base
	joke    Maker
	random  *rand.Rand
	next    int
}

func New(base *pack.Base, joke Maker, r *rand.Rand) *Game {
	return &Game{Phase: Lobby, Rounds: 2, Seen: map[string]bool{}, base: base, joke: joke, random: r}
}

func (g *Game) Player(id int) *Player {
	for _, p := range g.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func Clean(text string, most int) string {
	text = strings.Join(strings.FieldsFunc(text, func(c rune) bool { return unicode.IsSpace(c) || !unicode.IsPrint(c) }), " ")
	if r := []rune(text); len(r) > most {
		text = string(r[:most])
	}
	return text
}

func (g *Game) Join(name string, face int, token string) (*Player, error) {
	name = Clean(name, 14)
	if utf8.RuneCountInString(name) == 0 {
		return nil, ErrName
	}
	if len(g.Players) >= MaxPlayers {
		return nil, ErrFull
	}
	for _, p := range g.Players {
		if strings.EqualFold(p.Name, name) {
			return nil, ErrTaken
		}
	}
	g.next++
	p := &Player{ID: g.next, Name: name, Face: min(max(face, 0), 11), Token: token, pick: -1, Online: true}
	g.Players = append(g.Players, p)
	return p, nil
}

func (g *Game) Kick(id int, now time.Time) {
	g.Players = slices.DeleteFunc(g.Players, func(p *Player) bool { return p.ID == id })
	if len(g.Players) == 0 {
		*g = Game{Phase: Lobby, Rounds: g.Rounds, Mine: g.Mine, Seen: g.Seen, base: g.base, joke: g.joke, random: g.random, next: g.next}
		return
	}
	if g.Chooser == id {
		g.Chooser = g.last().ID
	}
	if g.Turn == id && (g.Phase == Answer || g.Phase == Said) {
		g.Turn = 0
		g.reveal(now)
	}
	g.everyone(now)
}

func (g *Game) set(phase Phase, now time.Time, long time.Duration) {
	g.Phase, g.Until, g.Paused = phase, now.Add(long), 0
}

func (g *Game) Start(now time.Time, rounds int) error {
	if g.Phase != Lobby && g.Phase != End || len(g.Players) == 0 {
		return ErrNot
	}
	g.Rounds, g.Round = min(max(rounds, 1), 3), 0
	for _, p := range g.Players {
		p.Score, p.Gain, p.Correct, p.Wrong, p.Fast = 0, 0, 0, 0, 0
	}
	g.Chooser = g.Players[g.random.IntN(len(g.Players))].ID
	g.Theme = pack.Theme{}
	g.board(now)
	return nil
}

func (g *Game) board(now time.Time) {
	g.Round++
	g.Jokes = 0
	g.Names, g.Cells = nil, nil
	for _, t := range g.base.Pick(Themes-1, g.Mine.Themes, g.Seen, g.random) {
		row := []Cell{}
		for i, q := range t.Questions {
			row = append(row, Cell{Question: q, Value: (i + 1) * 100 * g.Round})
		}
		g.Names, g.Cells = append(g.Names, t.Name), append(g.Cells, row)
	}
	if len(g.Players) > 1 {
		row := g.Cells[g.random.IntN(len(g.Cells))]
		row[1+g.random.IntN(len(row)-1)].cat = true
	}
	var row []Cell
	for i := range pack.Rows {
		if j, ok := g.joke(); ok {
			right := j.Words[0]
			words := j.Words[:]
			g.random.Shuffle(4, func(a, b int) { words[a], words[b] = words[b], words[a] })
			row = append(row, Cell{Question: pack.Question{Text: j.Text, Answers: []string{right}}, Value: (i + 1) * 100 * g.Round, words: words, right: slices.Index(words, right)})
		}
	}
	if len(row) == pack.Rows {
		g.Names, g.Cells = append(g.Names, Neural), append(g.Cells, row)
	}
	g.set(Board, now, NoLimit)
}

func (g *Game) Cell() *Cell { return &g.Cells[g.At[0]][g.At[1]] }

func (g *Game) Choose(theme, row int, now time.Time) error {
	if g.Phase != Board || theme < 0 || theme >= len(g.Cells) || row < 0 || row >= len(g.Cells[theme]) || g.Cells[theme][row].Used {
		return ErrNot
	}
	g.At = [2]int{theme, row}
	c := g.Cell()
	c.Used = true
	g.Turn, g.Typed, g.Good, g.Judged = 0, "", false, false
	g.clear()
	switch {
	case c.words != nil:
		g.Options = nil
		for _, w := range c.words {
			g.Options = append(g.Options, Option{Text: w})
		}
		g.set(Choice, now, 30*time.Second)
	case c.cat:
		g.set(Cat, now, 25*time.Second)
	default:
		g.read(now)
	}
	return nil
}

func (g *Game) clear() {
	for _, p := range g.Players {
		p.out, p.wait, p.text, p.pick, p.done, p.right, p.Gain = false, time.Time{}, "", -1, false, false, 0
	}
}

// read gives time to read the question before anybody may press.
func (g *Game) read(now time.Time) {
	long := 1500*time.Millisecond + time.Duration(utf8.RuneCountInString(g.Cell().Text))*45*time.Millisecond
	g.set(Reading, now, min(long, 8*time.Second))
}

// Give hands the cat in a bag over.
func (g *Game) Give(from, to int, now time.Time) error {
	if g.Phase != Cat || from != g.Chooser || to == from || g.Player(to) == nil {
		return ErrNot
	}
	g.answer(to, now, 45*time.Second)
	return nil
}

func (g *Game) answer(id int, now time.Time, long time.Duration) {
	g.Turn, g.Typed, g.Judged = id, "", false
	g.set(Answer, now, long)
}

// Press is the big button.
func (g *Game) Press(id int, now time.Time) error {
	p := g.Player(id)
	if p == nil || p.out || g.Paused > 0 {
		return ErrNot
	}
	if g.Phase == Reading {
		p.wait = g.Until.Add(early)
		return nil
	}
	if g.Phase != Buzz || now.Before(p.wait) {
		return ErrNot
	}
	if fast := now.Sub(g.Opened); p.Fast == 0 || fast < p.Fast {
		p.Fast = fast
	}
	g.left = max(g.Until.Sub(now), 8*time.Second)
	g.answer(id, now, 25*time.Second)
	return nil
}

func (g *Game) add(p *Player, points int) {
	p.Score += points
	p.Gain += points
}

// Type is an answer, an invented word or the answer of the final.
func (g *Game) Type(id int, text string, now time.Time) error {
	p, text := g.Player(id), Clean(text, 60)
	if p == nil || text == "" || g.Paused > 0 {
		return ErrNot
	}
	switch {
	case g.Phase == Answer && id == g.Turn:
		g.judge(text, pack.Right(text, g.Cell().Answers), now)
	case g.Phase == Invent && !p.done:
		p.text, p.done = Clean(text, 24), true
		g.everyone(now)
	case g.Phase == Final && !p.done && p.stake >= 0:
		p.text, p.done = text, true
		g.everyone(now)
	default:
		return ErrNot
	}
	return nil
}

func (g *Game) judge(text string, good bool, now time.Time) {
	p, c := g.Player(g.Turn), g.Cell()
	g.Typed, g.Good, g.Judged = text, good, true
	if good {
		p.Correct++
		g.add(p, c.Value)
		g.Chooser = p.ID
		g.reveal(now)
		return
	}
	p.Wrong++
	p.out = true
	g.add(p, -c.Value)
	if g.Phase == Said || c.cat || !slices.ContainsFunc(g.Players, func(p *Player) bool { return !p.out && p.Online }) {
		g.reveal(now)
		return
	}
	g.Opened = now
	g.set(Buzz, now, g.left)
}

// Say is for those who would rather speak than type. The right answer is shown at once,
// so after a mistake nobody else gets a try.
func (g *Game) Say(id int, now time.Time) error {
	if g.Phase != Answer || id != g.Turn || g.Paused > 0 {
		return ErrNot
	}
	g.set(Said, now, 40*time.Second)
	return nil
}

// Verdict on what was said comes from anybody else, or from the laptop (0).
func (g *Game) Verdict(by int, good bool, now time.Time) error {
	if g.Phase != Said || by == g.Turn || g.Player(g.Turn) == nil {
		return ErrNot
	}
	g.judge("", good, now)
	return nil
}

// Overrule is for the people in the room: the last answer was right after all, or was not.
func (g *Game) Overrule(now time.Time) error {
	p := g.Player(g.Turn)
	if p == nil || !g.Judged || g.Phase != Buzz && g.Phase != Reveal {
		return ErrNot
	}
	c := g.Cell()
	g.Good = !g.Good
	if g.Good {
		p.Correct, p.Wrong, p.out = p.Correct+1, p.Wrong-1, false
		g.add(p, 2*c.Value)
		g.Chooser = p.ID
	} else {
		p.Correct, p.Wrong, p.out = p.Correct-1, p.Wrong+1, true
		g.add(p, -2*c.Value)
	}
	g.reveal(now)
	return nil
}

func (g *Game) reveal(now time.Time) { g.set(Reveal, now, 9*time.Second) }

// Pick is a choice among words: in a question of the network and in the vote.
func (g *Game) Pick(id, option int, now time.Time) error {
	p := g.Player(id)
	if p == nil || p.done || option < 0 || option >= len(g.Options) || g.Paused > 0 || g.Phase != Choice && g.Phase != Vote || g.Phase == Vote && g.Options[option].By == id {
		return ErrNot
	}
	p.pick, p.done = option, true
	g.everyone(now)
	return nil
}

func (g *Game) Stake(id, points int, now time.Time) error {
	p := g.Player(id)
	if p == nil || g.Phase != Stake || p.done || g.Paused > 0 {
		return ErrNot
	}
	p.stake, p.done = min(max(points, 0), Most(p)), true
	g.everyone(now)
	return nil
}

// Most is the largest stake. Who has nothing may still risk a little: nobody sits the final out.
func Most(p *Player) int { return max(p.Score, 500) }

// everyone goes on without waiting for the clock when all have answered.
func (g *Game) everyone(now time.Time) {
	switch g.Phase {
	case Choice, Invent, Vote, Stake, Final:
	default:
		return
	}
	someone := false
	for _, p := range g.Players {
		if p.Online && !p.done {
			return
		}
		someone = someone || p.done
	}
	if someone {
		g.finish(now)
	}
}

// Left is called when a phone goes away: the others should not wait for it.
func (g *Game) Left(id int, now time.Time) {
	if p := g.Player(id); p != nil {
		p.Online = false
		g.everyone(now)
	}
}

func (g *Game) Tick(now time.Time) bool {
	if g.Phase == Lobby || g.Phase == End || g.Paused > 0 || now.Before(g.Until) {
		return false
	}
	g.finish(now)
	return true
}

// Skip is the button "next" on the laptop.
func (g *Game) Skip(now time.Time) error {
	if g.Phase == Lobby || g.Phase == End || g.Phase == Board {
		return ErrNot
	}
	g.finish(now)
	return nil
}

func (g *Game) Pause(now time.Time) {
	switch {
	case g.Phase == Lobby || g.Phase == End || g.Phase == Board:
	case g.Paused > 0:
		g.Until, g.Paused = now.Add(g.Paused), 0
	default:
		g.Paused = max(g.Until.Sub(now), time.Millisecond)
	}
}

// finish ends the current phase, whether the clock ran out or everybody is ready.
func (g *Game) finish(now time.Time) {
	switch g.Phase {
	case Reading:
		g.Opened = now
		g.set(Buzz, now, 15*time.Second)
	case Buzz:
		g.reveal(now)
	case Answer, Said:
		if g.Player(g.Turn) == nil {
			g.reveal(now)
		} else {
			g.judge("", false, now)
		}
	case Cat:
		others := slices.DeleteFunc(slices.Clone(g.Players), func(p *Player) bool { return p.ID == g.Chooser })
		if len(others) == 0 {
			g.read(now)
			return
		}
		g.answer(others[g.random.IntN(len(others))].ID, now, 45*time.Second)
	case Choice:
		c := g.Cell()
		for _, p := range g.Players {
			if p.pick >= 0 {
				g.Options[p.pick].Votes = append(g.Options[p.pick].Votes, p.ID)
			}
			if p.right = p.pick == c.right; p.right {
				g.add(p, c.Value)
			}
		}
		g.reveal(now)
	case Reveal:
		g.after(now)
	case Invent:
		g.vote(now)
	case Vote:
		for _, p := range g.Players {
			if p.pick < 0 {
				continue
			}
			o := &g.Options[p.pick]
			o.Votes = append(o.Votes, p.ID)
			if o.By == 0 {
				g.add(p, 300*g.Round)
			} else if author := g.Player(o.By); author != nil {
				g.add(author, 200*g.Round)
			}
		}
		g.set(Votes, now, 14*time.Second)
	case Votes:
		g.jokes(now)
	case Stake:
		for _, p := range g.Players {
			if !p.done {
				p.stake = 0
			}
			p.done, p.text = false, ""
		}
		g.set(Final, now, 60*time.Second)
	case Final:
		for _, p := range g.Players {
			if p.right = pack.Right(p.text, g.Theme.Questions[0].Answers); p.right {
				g.add(p, p.stake)
			} else {
				g.add(p, -p.stake)
			}
		}
		g.set(FinalEnd, now, 15*time.Second)
	case FinalEnd:
		g.set(End, now, NoLimit)
	}
}

// OverruleFinal changes the verdict on one answer of the final.
func (g *Game) OverruleFinal(id int, now time.Time) error {
	p := g.Player(id)
	if g.Phase != FinalEnd || p == nil {
		return ErrNot
	}
	if p.right = !p.right; p.right {
		g.add(p, 2*p.stake)
	} else {
		g.add(p, -2*p.stake)
	}
	g.set(FinalEnd, now, 15*time.Second)
	return nil
}

func (g *Game) after(now time.Time) {
	for _, row := range g.Cells {
		for _, c := range row {
			if !c.Used {
				g.set(Board, now, NoLimit)
				return
			}
		}
	}
	g.jokes(now)
}

// EndRound leaves the rest of the board: for those who are in a hurry.
func (g *Game) EndRound(now time.Time) error {
	if g.Phase != Board {
		return ErrNot
	}
	g.jokes(now)
	return nil
}

const jokesInRound = 2

// jokes is the game between rounds: make up a word that sounds more real than the network's.
func (g *Game) jokes(now time.Time) {
	if len(g.Players) >= 2 && g.Jokes < jokesInRound {
		if j, ok := g.joke(); ok {
			g.Jokes++
			g.clear()
			g.Joke, g.Options = j.Text, []Option{{Text: j.Words[0]}}
			g.set(Invent, now, 70*time.Second)
			return
		}
	}
	if g.Round < g.Rounds {
		g.Chooser = g.last().ID // the next round is begun by the one who is behind
		g.board(now)
		return
	}
	g.clear()
	g.Theme = g.base.Final(g.Mine.Finals, g.Seen, g.random)
	for _, p := range g.Players {
		p.stake = 0
	}
	g.set(Stake, now, 45*time.Second)
}

func (g *Game) last() *Player {
	return slices.MinFunc(g.Players, func(a, b *Player) int { return a.Score - b.Score })
}

func (g *Game) vote(now time.Time) {
	for _, p := range g.Players {
		if p.text != "" && !slices.ContainsFunc(g.Options, func(o Option) bool { return strings.EqualFold(o.Text, p.text) }) {
			g.Options = append(g.Options, Option{Text: strings.ToLower(p.text), By: p.ID})
		}
		p.done, p.pick = false, -1
	}
	if len(g.Options) < 2 {
		g.jokes(now)
		return
	}
	g.random.Shuffle(len(g.Options), func(i, j int) { g.Options[i], g.Options[j] = g.Options[j], g.Options[i] })
	g.set(Vote, now, 35*time.Second)
}

// Fix corrects a score by hand.
func (g *Game) Fix(id, points int) error {
	p := g.Player(id)
	if p == nil || points < -10000 || points > 10000 {
		return ErrNot
	}
	p.Score += points
	return nil
}
