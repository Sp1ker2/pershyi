package room

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"pershyi/server/internal/brain"
	"pershyi/server/internal/game"
	"pershyi/server/internal/pack"
)

func serve(t *testing.T) *httptest.Server {
	base, err := pack.Load()
	if err != nil {
		t.Fatal(err)
	}
	rs := New(base, func() (brain.Joke, bool) {
		return brain.Joke{Text: "Прилад для тиші", Words: [4]string{"а", "б", "в", fmt.Sprint(rand.Int())}}, true
	})
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rooms", rs.Create)
	mux.HandleFunc("POST /api/rooms/{code}/players", rs.Join)
	mux.HandleFunc("POST /api/rooms/{code}/pack", rs.Pack)
	mux.HandleFunc("GET /api/rooms/{code}/ws", rs.Socket)
	mux.HandleFunc("GET /api/rooms/{code}/screens", rs.Waiting)
	mux.HandleFunc("POST /api/rooms/{code}/screens", rs.Let)
	mux.HandleFunc("POST /api/screens", rs.Wait)
	mux.HandleFunc("GET /api/screens", rs.Ask)
	ctx, stop := context.WithCancel(context.Background())
	go rs.Run(ctx)
	s := httptest.NewServer(mux)
	t.Cleanup(func() { stop(); s.Close() })
	return s
}

func post(t *testing.T, url, body, key string) (int, map[string]any) {
	t.Helper()
	r, _ := http.NewRequest("POST", url, strings.NewReader(body))
	r.Header.Set("X-Key", key)
	a, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Body.Close()
	var out map[string]any
	json.NewDecoder(a.Body).Decode(&out)
	return a.StatusCode, out
}

type wire struct {
	*websocket.Conn
	t *testing.T
}

func dial(t *testing.T, s *httptest.Server, code, hello string) wire {
	t.Helper()
	c, _, err := websocket.Dial(context.Background(), s.URL+"/api/rooms/"+code+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.CloseNow() })
	w := wire{c, t}
	w.say(hello)
	return w
}

func (w wire) say(text string) {
	w.Write(context.Background(), websocket.MessageText, []byte(text))
}

// until reads states until one of them fits.
func (w wire) until(what string, fits func(game.View) bool) game.View {
	w.t.Helper()
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	for {
		_, b, err := w.Read(ctx)
		if err != nil {
			w.t.Fatal(what, err)
		}
		var v game.View
		json.Unmarshal(b, &v)
		if fits(v) {
			return v
		}
	}
}

func open(t *testing.T, s *httptest.Server) (code, key string) {
	_, made := post(t, s.URL+"/api/rooms", "", "")
	return made["code"].(string), made["key"].(string)
}

func TestOnlyTheLaptopRunsTheGame(t *testing.T) {
	s := serve(t)
	code, key := open(t, s)
	_, me := post(t, s.URL+"/api/rooms/"+code+"/players", `{"name":"Мама","face":3}`, "")
	phone := dial(t, s, code, fmt.Sprintf(`{"token":%q}`, me["token"]))
	phone.until("lobby", func(v game.View) bool { return v.Me == 1 })
	phone.say(`{"do":"start","a":2}`)
	phone.say(`{"do":"fix","a":1,"b":500}`)
	screen := dial(t, s, code, fmt.Sprintf(`{"key":%q}`, key))
	if v := screen.until("lobby", func(game.View) bool { return true }); v.Phase != game.Lobby || v.Players[0].Score != 0 {
		t.Fatal("a phone started the game or gave itself points")
	}
	screen.say(`{"do":"start","a":2}`)
	phone.until("board", func(v game.View) bool { return v.Phase == game.Board && len(v.Board) == 6 })
}

func TestStrangersAreNotLetIn(t *testing.T) {
	s := serve(t)
	code, _ := open(t, s)
	for _, hello := range []string{`{}`, `{"token":""}`, `{"key":"0"}`, `rubbish`} {
		ws := dial(t, s, code, hello)
		ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
		if _, b, err := ws.Read(ctx); err == nil {
			t.Errorf("%s got %s", hello, b)
		}
		stop()
	}
	if status, _ := post(t, s.URL+"/api/rooms/"+code+"/pack", "# Т", "wrong"); status != http.StatusForbidden {
		t.Error("somebody else's questions:", status)
	}
	_, _, err := websocket.Dial(context.Background(), s.URL+"/api/rooms/"+code+"/ws", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://evil.example"}}})
	if err == nil {
		t.Error("another site got a socket")
	}
}

func TestCodesCannotBeGuessedByTrying(t *testing.T) {
	s := serve(t)
	last := 0
	for i := range 40 {
		last, _ = post(t, fmt.Sprintf("%s/api/rooms/%04d/players", s.URL, i), `{"name":"а"}`, "")
	}
	if last != http.StatusTooManyRequests {
		t.Fatal(last)
	}
}

func TestAPhoneComesBackWithItsPoints(t *testing.T) {
	s := serve(t)
	code, key := open(t, s)
	_, me := post(t, s.URL+"/api/rooms/"+code+"/players", `{"name":"Тато"}`, "")
	hello := fmt.Sprintf(`{"token":%q}`, me["token"])
	screen := dial(t, s, code, fmt.Sprintf(`{"key":%q}`, key))
	phone := dial(t, s, code, hello)
	screen.say(`{"do":"fix","a":1,"b":700}`)
	phone.until("points", func(v game.View) bool { return v.Players[0].Score == 700 })
	phone.CloseNow()
	screen.until("offline", func(v game.View) bool { return !v.Players[0].Online })
	dial(t, s, code, hello).until("back", func(v game.View) bool { return v.Players[0].Online && v.Players[0].Score == 700 })
}

func TestOwnQuestions(t *testing.T) {
	s := serve(t)
	code, key := open(t, s)
	status, out := post(t, s.URL+"/api/rooms/"+code+"/pack", "# Дача\n"+strings.Repeat("питання = відповідь\n", 6), key)
	if status != 200 || out["themes"] != 1.0 {
		t.Fatal(status, out)
	}
	if status, out = post(t, s.URL+"/api/rooms/"+code+"/pack", "# Дача\nодне = є", key); status != 422 {
		t.Fatal(status, out)
	}
}
