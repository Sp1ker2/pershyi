package brain

import (
	"math/rand/v2"
	"testing"
)

func TestJokesAreNewWords(t *testing.T) {
	n, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	r, made := rand.New(rand.NewPCG(1, 2)), 0
	for range 150 {
		j, ok := n.Joke(r)
		if !ok {
			continue
		}
		made++
		t.Log(j.Text, j.Words)
		for _, w := range j.Words {
			if n.known[w] {
				t.Errorf("%s is a real word", w)
			}
		}
	}
	t.Log(made, "jokes")
	if made < 20 {
		t.Fatalf("only %d jokes out of 150", made)
	}
}

func TestRudeRootsAreCaught(t *testing.T) {
	if clean("Старий мудак") || !clean("шлакоблокунь") {
		t.Fatal("the filter is wrong")
	}
}
