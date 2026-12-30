// Package room connects screens and phones to games.
package room

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	mathrand "math/rand/v2"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"pershyi/server/internal/game"
	"pershyi/server/internal/pack"
)

const (
	maxRooms = 200
	idle     = 3 * time.Hour
	perIP    = 24 // open connections: a family behind one router fits
)

type client struct {
	id   int // 0 is the big screen
	out  chan []byte
	stop context.CancelFunc
}

type room struct {
	mu      sync.Mutex
	code    string
	key     string // whoever has it runs the game
	game    *game.Game
	clients map[*client]bool
	used    time.Time
}

type Rooms struct {
	mu      sync.Mutex
	list    map[string]*room
	conns   map[string]int
	made    map[string][]time.Time
	wrong   map[string][]time.Time
	screens map[string]*screen // televisions that wait to be let in
	base    *pack.Base
	joke    game.Maker
}

func New(base *pack.Base, joke game.Maker) *Rooms {
	return &Rooms{list: map[string]*room{}, conns: map[string]int{}, made: map[string][]time.Time{}, wrong: map[string][]time.Time{}, screens: map[string]*screen{}, base: base, joke: joke}
}

func secret() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// same compares keys so that the time of the answer tells nothing.
func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func dice(from, to int) int { return from + mathrand.IntN(to-from+1) }

func ip(r *http.Request) string {
	at := strings.LastIndex(r.RemoteAddr, ":")
	return r.RemoteAddr[:max(at, 0)]
}

// often counts what an address did in the last minute. The lock must be held.
func often(log map[string][]time.Time, who string, most int, add bool) bool {
	now, fresh := time.Now(), []time.Time{}
	for _, t := range log[who] {
		if now.Sub(t) < time.Minute {
			fresh = append(fresh, t)
		}
	}
	over := len(fresh) >= most
	if add && !over {
		fresh = append(fresh, now)
	}
	if len(fresh) == 0 {
		delete(log, who)
	} else {
		log[who] = fresh
	}
	return over
}

// Run moves the clocks and forgets rooms nobody plays in.
func (rs *Rooms) Run(ctx context.Context) {
	tick, clean := time.NewTicker(50*time.Millisecond), time.NewTicker(time.Minute)
	defer tick.Stop()
	defer clean.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			for _, r := range rs.all() {
				r.mu.Lock()
				if r.game.Tick(now) {
					r.send(now)
				}
				r.mu.Unlock()
			}
		case now := <-clean.C:
			rs.mu.Lock()
			for code, r := range rs.list {
				r.mu.Lock()
				if now.Sub(r.used) > idle {
					delete(rs.list, code)
					for c := range r.clients {
						c.stop()
					}
				}
				r.mu.Unlock()
			}
			rs.mu.Unlock()
		}
	}
}

func (rs *Rooms) all() []*room {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	out := make([]*room, 0, len(rs.list))
	for _, r := range rs.list {
		out = append(out, r)
	}
	return out
}

// Create is POST /api/rooms. With the code and the key of an old room everybody moves from there.
func (rs *Rooms) Create(w http.ResponseWriter, r *http.Request) {
	var old struct{ Code, Key string }
	json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&old) // may be empty
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if len(rs.list) >= maxRooms || often(rs.made, ip(r), 60, true) {
		fail(w, http.StatusTooManyRequests, "Забагато кімнат, зачекайте хвилину")
		return
	}
	code := ""
	for code == "" || rs.list[code] != nil {
		code = fmt.Sprint(dice(1000, 9999))
	}
	made := &room{code: code, key: secret(), clients: map[*client]bool{}, used: time.Now()}
	made.game = game.New(rs.base, rs.joke, mathrand.New(mathrand.NewPCG(mathrand.Uint64(), mathrand.Uint64())))
	rs.move(old.Code, old.Key, made)
	rs.list[code] = made
	answer(w, map[string]string{"code": code, "key": made.key})
}

func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": text})
}

func (rs *Rooms) find(w http.ResponseWriter, r *http.Request) *room {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if often(rs.wrong, ip(r), 30, false) {
		fail(w, http.StatusTooManyRequests, "Забагато спроб, зачекайте хвилину")
		return nil
	}
	found := rs.list[r.PathValue("code")]
	if found == nil {
		often(rs.wrong, ip(r), 30, true)
		fail(w, http.StatusNotFound, "Такої кімнати немає")
	}
	return found
}

// Join is POST /api/rooms/{code}/players.
func (rs *Rooms) Join(w http.ResponseWriter, r *http.Request) {
	found := rs.find(w, r)
	if found == nil {
		return
	}
	var in struct {
		Name string
		Face int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in) != nil {
		fail(w, http.StatusBadRequest, "Не вдалося прочитати ім’я")
		return
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	p, err := found.game.Join(in.Name, in.Face, secret())
	if err != nil {
		fail(w, http.StatusConflict, err.Error())
		return
	}
	found.send(time.Now())
	answer(w, map[string]string{"token": p.Token})
}

// Pack is POST /api/rooms/{code}/pack: own questions, as text or as a .siq file.
func (rs *Rooms) Pack(w http.ResponseWriter, r *http.Request) {
	found := rs.host(w, r)
	if found == nil {
		return
	}
	file, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 100<<20))
	if err != nil {
		fail(w, http.StatusRequestEntityTooLarge, "Файл завеликий")
		return
	}
	var p pack.Pack
	if strings.HasPrefix(string(file[:min(2, len(file))]), "PK") {
		p, err = pack.ReadSIQ(file)
	} else {
		p, err = pack.Read(string(file))
	}
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	found.game.Mine = p
	found.send(time.Now())
	answer(w, map[string]int{"themes": len(p.Themes), "finals": len(p.Finals)})
}

func (r *room) send(now time.Time) {
	for c := range r.clients {
		b, _ := json.Marshal(r.game.View(c.id, now))
		select {
		case c.out <- b:
		default: // too slow: it will connect again and get the fresh state
			c.stop()
		}
	}
}

type order struct {
	Do   string
	A, B int
	Text string
}

// Socket is GET /api/rooms/{code}/ws. The first message says who it is.
func (rs *Rooms) Socket(w http.ResponseWriter, r *http.Request) {
	found, who := rs.find(w, r), ip(r)
	if found == nil {
		return
	}
	rs.mu.Lock()
	if rs.conns[who] >= perIP {
		rs.mu.Unlock()
		fail(w, http.StatusTooManyRequests, "Забагато з’єднань")
		return
	}
	rs.conns[who]++
	rs.mu.Unlock()
	defer func() {
		rs.mu.Lock()
		if rs.conns[who]--; rs.conns[who] == 0 {
			delete(rs.conns, who)
		}
		rs.mu.Unlock()
	}()
	ws, err := websocket.Accept(w, r, nil) // other sites are refused by Origin
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(2 << 10)
	ctx, stop := context.WithCancel(r.Context())
	defer stop()

	hello, done := context.WithTimeout(ctx, 5*time.Second)
	_, b, err := ws.Read(hello)
	done()
	var in struct{ Token, Key string }
	if err != nil || json.Unmarshal(b, &in) != nil {
		return
	}
	c := &client{out: make(chan []byte, 32), stop: stop}
	if !found.enter(c, in.Token, in.Key) {
		ws.Close(4001, "unknown")
		return
	}
	defer found.leave(c)
	go c.write(ctx, ws)

	budget, last := 30.0, time.Now()
	for {
		_, b, err := ws.Read(ctx)
		if err != nil {
			return
		}
		now := time.Now()
		budget = min(30, budget+now.Sub(last).Seconds()*12) - 1
		last = now
		var o order
		if budget < 0 || json.Unmarshal(b, &o) != nil {
			continue
		}
		found.obey(c, o, now)
	}
}

func (c *client) write(ctx context.Context, ws *websocket.Conn) {
	defer c.stop()
	ping := time.NewTicker(10 * time.Second)
	defer ping.Stop()
	for {
		limit, done := context.WithTimeout(ctx, 6*time.Second)
		var err error
		select {
		case <-ctx.Done():
			err = ctx.Err()
		case b := <-c.out:
			err = ws.Write(limit, websocket.MessageText, b)
		case <-ping.C:
			err = ws.Ping(limit)
		}
		done()
		if err != nil {
			return
		}
	}
}

func (r *room) enter(c *client, token, key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !same(key, r.key) {
		for _, p := range r.game.Players {
			if token != "" && p.Token == token {
				c.id, p.Online = p.ID, true
			}
		}
		if c.id == 0 {
			return false
		}
	}
	now := time.Now()
	r.clients[c], r.used = true, now
	r.send(now)
	return true
}

func (r *room) leave(c *client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.clients, c)
	for other := range r.clients {
		if other.id == c.id {
			return
		}
	}
	if c.id > 0 {
		r.game.Left(c.id, time.Now())
	}
	r.send(time.Now())
}

var errUnknown = errors.New("unknown order")

func (r *room) obey(c *client, o order, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.used = now
	g, err := r.game, errUnknown
	if o.Do == "choose" && (c.id == 0 || c.id == g.Chooser) {
		err = g.Choose(o.A, o.B, now)
	} else if o.Do == "give" {
		from := c.id
		if from == 0 {
			from = g.Chooser
		}
		err = g.Give(from, o.A, now)
	} else if o.Do == "verdict" {
		err = g.Verdict(c.id, o.A == 1, now)
	} else if c.id == 0 {
		err = r.host(o, now)
	} else {
		switch o.Do {
		case "press":
			err = g.Press(c.id, now)
		case "type":
			err = g.Type(c.id, o.Text, now)
		case "say":
			err = g.Say(c.id, now)
		case "pick":
			err = g.Pick(c.id, o.A, now)
		case "stake":
			err = g.Stake(c.id, o.A, now)
		case "leave":
			g.Kick(c.id, now)
			err = nil
		}
	}
	if err != nil {
		slog.Debug("refused", "player", c.id, "why", err) // not the order itself: anybody can write anything there
		return
	}
	r.send(now)
}

func (r *room) host(o order, now time.Time) error {
	g := r.game
	switch o.Do {
	case "start":
		return g.Start(now, g.Rounds)
	case "rounds":
		return g.Plan(o.A)
	case "skip":
		// Two screens run the game. If both were pressed at once, only the first one counts.
		if o.Text != "" && o.Text != string(g.Phase) {
			return game.ErrNot
		}
		return g.Skip(now)
	case "pause":
		if o.A == 1 == (g.Paused > 0) {
			return game.ErrNot
		}
		g.Pause(now)
	case "overrule":
		if o.A > 0 {
			return g.OverruleFinal(o.A, now)
		}
		return g.Overrule(now)
	case "round":
		return g.EndRound(now)
	case "fix":
		return g.Fix(o.A, o.B)
	case "kick":
		g.Kick(o.A, now)
	default:
		return errUnknown
	}
	return nil
}
