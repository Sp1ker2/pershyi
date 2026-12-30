package room

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"time"
)

// A television has no keyboard to speak of, so it is let in from the laptop: it shows
// a number, and the one who runs the game presses that number. Nobody else can do it.

const (
	asleep  = 10 * time.Second // a television that has not asked for so long is switched off
	perHome = 3                // televisions of one address waiting at the same time
)

type screen struct {
	number int
	from   string
	seen   time.Time
	room   *room // where it was let in
}

// waiting forgets the televisions that are gone. The lock must be held.
func (rs *Rooms) waiting(now time.Time) map[int]*screen {
	out := map[int]*screen{}
	for secret, s := range rs.screens {
		if now.Sub(s.seen) > asleep {
			delete(rs.screens, secret)
		} else if s.room == nil {
			out[s.number] = s
		}
	}
	return out
}

// Wait is POST /api/screens: a television asks to be let in.
func (rs *Rooms) Wait(w http.ResponseWriter, r *http.Request) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	now, who, same := time.Now(), ip(r), 0
	numbers := rs.waiting(now)
	for _, s := range numbers {
		if s.from == who {
			same++
		}
	}
	if same >= perHome || len(numbers) >= maxRooms {
		fail(w, http.StatusTooManyRequests, "Забагато екранів чекають, спробуйте за хвилину")
		return
	}
	s := &screen{number: dice(100, 999), from: who, seen: now}
	for numbers[s.number] != nil {
		s.number = dice(100, 999)
	}
	id := secret()
	rs.screens[id] = s
	answer(w, map[string]any{"screen": id, "number": s.number})
}

// Ask is GET /api/screens: has anybody let this television in?
func (rs *Rooms) Ask(w http.ResponseWriter, r *http.Request) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	now, id := time.Now(), r.Header.Get("X-Screen")
	rs.waiting(now)
	s := rs.screens[id]
	if s == nil {
		fail(w, http.StatusNotFound, "Цей екран уже не чекає")
		return
	}
	s.seen = now
	if s.room == nil {
		answer(w, map[string]string{})
		return
	}
	delete(rs.screens, id)
	answer(w, map[string]string{"code": s.room.code, "key": s.room.key})
}

// Waiting is GET /api/rooms/{code}/screens: the numbers the host may let in.
func (rs *Rooms) Waiting(w http.ResponseWriter, r *http.Request) {
	if rs.host(w, r) == nil {
		return
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	numbers := slices.Sorted(maps.Keys(rs.waiting(time.Now())))
	if numbers == nil {
		numbers = []int{}
	}
	answer(w, map[string]any{"numbers": numbers})
}

// Let is POST /api/rooms/{code}/screens: this television runs the game too.
func (rs *Rooms) Let(w http.ResponseWriter, r *http.Request) {
	found := rs.host(w, r)
	if found == nil {
		return
	}
	var in struct{ Number int }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in) != nil {
		fail(w, http.StatusBadRequest, "Потрібне число з телевізора")
		return
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	s := rs.waiting(time.Now())[in.Number]
	if s == nil {
		fail(w, http.StatusNotFound, "Телевізор із таким числом не чекає")
		return
	}
	s.room = found
	answer(w, map[string]int{"number": s.number})
}

// host finds the room for the one who has its key.
func (rs *Rooms) host(w http.ResponseWriter, r *http.Request) *room {
	found := rs.find(w, r)
	if found != nil && !same(r.Header.Get("X-Key"), found.key) {
		fail(w, http.StatusForbidden, "Це може лише ведучий екран")
		return nil
	}
	return found
}

// move takes everybody from an old room to the new one, so that a new game
// does not begin with letting the television in and scanning the code again.
func (rs *Rooms) move(from, key string, to *room) {
	old := rs.list[from]
	if old == nil || !same(key, old.key) {
		return
	}
	delete(rs.list, from)
	old.mu.Lock()
	defer old.mu.Unlock()
	to.game.Mine, to.game.Seen, to.game.Rounds = old.game.Mine, old.game.Seen, old.game.Rounds
	for c := range old.clients {
		where := map[string]string{"code": to.code}
		if c.id == 0 {
			where["key"] = to.key
		}
		b, _ := json.Marshal(map[string]any{"move": where})
		select {
		case c.out <- b:
		default:
			c.stop()
		}
	}
}
