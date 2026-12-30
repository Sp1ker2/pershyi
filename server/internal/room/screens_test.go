package room

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"pershyi/server/internal/game"
)

func get(t *testing.T, s *httptest.Server, path, header, value string) (int, map[string]any) {
	t.Helper()
	r, _ := http.NewRequest("GET", s.URL+path, nil)
	r.Header.Set(header, value)
	a, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Body.Close()
	var out map[string]any
	json.NewDecoder(a.Body).Decode(&out)
	return a.StatusCode, out
}

func TestTheLaptopLetsATelevisionIn(t *testing.T) {
	s := serve(t)
	code, key := open(t, s)
	_, tv := post(t, s.URL+"/api/screens", "", "")
	id, number := tv["screen"].(string), tv["number"].(float64)
	if _, got := get(t, s, "/api/screens", "X-Screen", id); len(got) != 0 {
		t.Fatal("let in by itself", got)
	}
	let := fmt.Sprintf(`{"number":%v}`, number)
	for _, wrong := range []string{"", "0", id} {
		if status, _ := post(t, s.URL+"/api/rooms/"+code+"/screens", let, wrong); status != http.StatusForbidden {
			t.Error("let in by a stranger:", status)
		}
		if status, _ := get(t, s, "/api/rooms/"+code+"/screens", "X-Key", wrong); status != http.StatusForbidden {
			t.Error("a stranger sees the numbers:", status)
		}
	}
	if _, got := get(t, s, "/api/rooms/"+code+"/screens", "X-Key", key); got["numbers"].([]any)[0] != number {
		t.Fatal(got)
	}
	if status, got := post(t, s.URL+"/api/rooms/"+code+"/screens", let, key); status != 200 {
		t.Fatal(status, got)
	}
	_, got := get(t, s, "/api/screens", "X-Screen", id)
	if got["code"] != code || got["key"] != key {
		t.Fatal(got)
	}
	if status, _ := get(t, s, "/api/screens", "X-Screen", id); status != http.StatusNotFound {
		t.Error("the key can be taken twice")
	}
}

func TestTheQueueOfTelevisionsIsShort(t *testing.T) {
	s := serve(t)
	last := 0
	for range perHome + 1 {
		last, _ = post(t, s.URL+"/api/screens", "", "")
	}
	if last != http.StatusTooManyRequests {
		t.Fatal(last)
	}
}

func TestTwoScreensRunOneGame(t *testing.T) {
	s := serve(t)
	code, key := open(t, s)
	post(t, s.URL+"/api/rooms/"+code+"/players", `{"name":"Мама"}`, "")
	hello := fmt.Sprintf(`{"key":%q}`, key)
	laptop, tv := dial(t, s, code, hello), dial(t, s, code, hello)
	tv.say(`{"do":"rounds","a":3}`)
	laptop.until("rounds", func(v game.View) bool { return v.Rounds == 3 })
	laptop.say(`{"do":"start"}`)
	tv.until("board", func(v game.View) bool { return v.Phase == game.Board && v.Rounds == 3 })
	tv.say(`{"do":"choose","a":5,"b":0}`)
	laptop.until("question", func(v game.View) bool { return v.Phase == game.Choice })
	// Both press "next" at the same moment: the answer must not be skipped too.
	laptop.say(`{"do":"skip","text":"choice"}`)
	tv.until("answer", func(v game.View) bool { return v.Phase == game.Reveal })
	tv.say(`{"do":"skip","text":"choice"}`)
	tv.say(`{"do":"pause","a":1}`)
	laptop.until("still the answer", func(v game.View) bool { return v.Paused && v.Phase == game.Reveal })
}

func TestANewRoomTakesEverybodyAlong(t *testing.T) {
	s := serve(t)
	code, key := open(t, s)
	_, me := post(t, s.URL+"/api/rooms/"+code+"/players", `{"name":"Мама"}`, "")
	tv, phone := dial(t, s, code, fmt.Sprintf(`{"key":%q}`, key)), dial(t, s, code, fmt.Sprintf(`{"token":%q}`, me["token"]))
	phone.until("in", func(v game.View) bool { return v.Me == 1 })
	tv.until("in", func(v game.View) bool { return len(v.Players) == 1 && v.Players[0].Online })

	post(t, s.URL+"/api/rooms", fmt.Sprintf(`{"code":%q,"key":"wrong"}`, code), "")
	if status, _ := get(t, s, "/api/rooms/"+code+"/screens", "X-Key", key); status != 200 {
		t.Fatal("a stranger closed the room", status)
	}
	_, made := post(t, s.URL+"/api/rooms", fmt.Sprintf(`{"code":%q,"key":%q}`, code, key), "")
	for who, w := range map[string]wire{"tv": tv, "phone": phone} {
		var got struct{ Move struct{ Code, Key string } }
		for got.Move.Code == "" {
			_, b, err := w.Read(t.Context())
			if err != nil {
				t.Fatal(who, err)
			}
			json.Unmarshal(b, &got)
		}
		if got.Move.Code != made["code"] || (got.Move.Key == made["key"]) != (who == "tv") {
			t.Error(who, got)
		}
	}
	if status, _ := get(t, s, "/api/rooms/"+code+"/screens", "X-Key", key); status != http.StatusNotFound {
		t.Error("the old room is still open", status)
	}
}
