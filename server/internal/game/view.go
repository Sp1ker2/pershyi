package game

import "time"

// View is what a screen may know. The right answer is in it only after the question is over.
type View struct {
	Phase   Phase      `json:"phase"`
	Left    int        `json:"left"` // milliseconds on the clock, -1 when there is none
	Paused  bool       `json:"paused"`
	Round   int        `json:"round"`
	Rounds  int        `json:"rounds"`
	Players []Person   `json:"players"`
	Me      int        `json:"me"` // 0 is the big screen
	Chooser int        `json:"chooser"`
	Turn    int        `json:"turn"`
	Board   []Row      `json:"board"`
	At      *[2]int    `json:"at,omitempty"`
	Theme   string     `json:"theme,omitempty"`
	Value   int        `json:"value,omitempty"`
	Text    string     `json:"text,omitempty"`
	Flag    string     `json:"flag,omitempty"`
	Answer  string     `json:"answer,omitempty"`
	Typed   string     `json:"typed,omitempty"`
	Good    bool       `json:"good"`
	Judged  bool       `json:"judged"`
	Options []Choosing `json:"options,omitempty"`
	Most    int        `json:"most,omitempty"`
	Mine    int        `json:"mine"` // own themes that were loaded
	Out     bool       `json:"out"`  // this player cannot press any more
	Wait    int        `json:"wait"` // this player pressed too early
}

type Person struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Face    int    `json:"face"`
	Score   int    `json:"score"`
	Gain    int    `json:"gain"`
	Online  bool   `json:"online"`
	Done    bool   `json:"done"`
	Out     bool   `json:"out"`
	Text    string `json:"text,omitempty"`
	Stake   int    `json:"stake"`
	Right   bool   `json:"right"`
	Correct int    `json:"correct"`
	Wrong   int    `json:"wrong"`
	Fast    int    `json:"fast"`
}

type Row struct {
	Name  string `json:"name"`
	Cells []int  `json:"cells"` // 0 is a question that has been played
}

type Choosing struct {
	Text  string `json:"text"`
	Own   bool   `json:"own"` // the player's own word: no voting for it
	By    int    `json:"by"`
	Right bool   `json:"right"`
	Votes []int  `json:"votes"`
}

func (g *Game) View(me int, now time.Time) View {
	v := View{Phase: g.Phase, Left: -1, Paused: g.Paused > 0, Round: g.Round, Rounds: g.Rounds, Me: me, Chooser: g.Chooser, Mine: len(g.Mine.Themes), Players: []Person{}, Board: []Row{}}
	if g.Paused > 0 {
		v.Left = int(g.Paused.Milliseconds())
	} else if left := g.Until.Sub(now); g.Phase != Lobby && g.Phase != End && g.Phase != Board {
		v.Left = max(0, int(left.Milliseconds()))
	}
	for _, p := range g.Players {
		one := Person{ID: p.ID, Name: p.Name, Face: p.Face, Score: p.Score, Gain: p.Gain, Online: p.Online, Done: p.done, Out: p.out, Correct: p.Correct, Wrong: p.Wrong, Fast: int(p.Fast.Milliseconds())}
		if g.Phase == FinalEnd {
			one.Text, one.Stake, one.Right = p.text, p.stake, p.right
		}
		if p.ID == me {
			v.Out = p.out
			v.Wait = max(0, int(p.wait.Sub(now).Milliseconds()))
			v.Most = Most(p)
			one.Text, one.Stake = p.text, p.stake
		}
		v.Players = append(v.Players, one)
	}
	for i, row := range g.Cells {
		r := Row{Name: g.Names[i]}
		for _, c := range row {
			if c.Used {
				r.Cells = append(r.Cells, 0)
			} else {
				r.Cells = append(r.Cells, c.Value)
			}
		}
		v.Board = append(v.Board, r)
	}
	switch g.Phase {
	case Cat, Reading, Buzz, Answer, Said, Reveal, Choice:
		c, at := g.Cell(), g.At
		v.At, v.Theme, v.Value, v.Turn = &at, g.Names[at[0]], c.Value, g.Turn
		v.Typed, v.Good, v.Judged = g.Typed, g.Good, g.Judged
		if g.Phase != Cat {
			v.Text, v.Flag = c.Text, c.Flag
		}
		if g.Phase == Reveal || g.Phase == Said {
			v.Answer = c.Answers[0]
		}
		if c.words != nil {
			v.Options = g.options(me, g.Phase == Reveal, c.right)
		}
	case Invent:
		v.Text = g.Joke
	case Vote, Votes:
		v.Text = g.Joke
		v.Options = g.options(me, g.Phase == Votes, -1)
	case Stake:
		v.Theme = g.Theme.Name
	case Final, FinalEnd:
		v.Theme, v.Text = g.Theme.Name, g.Theme.Questions[0].Text
		if g.Phase == FinalEnd {
			v.Answer = g.Theme.Questions[0].Answers[0]
		}
	}
	return v
}

// options hides who wrote which word until the vote is over.
func (g *Game) options(me int, open bool, right int) []Choosing {
	out := []Choosing{}
	for i, o := range g.Options {
		c := Choosing{Text: o.Text, Votes: []int{}, By: -1, Own: me > 0 && o.By == me}
		if open {
			c.By, c.Votes = o.By, append(c.Votes, o.Votes...)
			c.Right = i == right || right < 0 && o.By == 0
		}
		out = append(out, c)
	}
	return out
}
