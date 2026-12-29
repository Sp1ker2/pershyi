// Package brain runs the little network that makes up Ukrainian words and their
// definitions. It was trained in the brain folder; here is only arithmetic.
package brain

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"io"
	"math"
	"math/rand/v2"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed brain.bin
var weights []byte

//go:embed words.gz
var words []byte

const layers = 2

type matrix struct {
	rows, cols int
	at         []float32
}

func (m matrix) row(i int) []float32 { return m.at[i*m.cols : (i+1)*m.cols] }

// add puts m·x + b into out.
func (m matrix) add(x, b, out []float32) {
	for i := range out {
		row := m.row(i)[:len(x)]
		var s0, s1, s2, s3 float32 // four sums at once: the processor adds them in parallel
		j := 0
		for ; j+3 < len(x); j += 4 {
			s0 += row[j] * x[j]
			s1 += row[j+1] * x[j+1]
			s2 += row[j+2] * x[j+2]
			s3 += row[j+3] * x[j+3]
		}
		for ; j < len(x); j++ {
			s0 += row[j] * x[j]
		}
		out[i] = b[i] + s0 + s1 + s2 + s3
	}
}

type layer struct {
	in, back   matrix
	inB, backB []float32
}

type Net struct {
	letters []rune
	number  map[rune]int
	small   matrix
	layers  [layers]layer
	out     matrix
	outB    []float32
	known   map[string]bool
}

// Joke is a definition of a thing that does not exist, and four words for it:
// the first one is what the network had in mind.
type Joke struct {
	Text  string
	Words [4]string
}

func Load() (*Net, error) {
	line := bytes.IndexByte(weights, '\n')
	var head struct {
		Letters string
		Tensors []struct {
			Name  string
			Shape []int
			Scale float32
		}
	}
	if err := json.Unmarshal(weights[:line], &head); err != nil {
		return nil, err
	}
	all, rest := map[string]matrix{}, weights[line+1:]
	for _, t := range head.Tensors {
		m := matrix{rows: t.Shape[0], cols: 1}
		if len(t.Shape) == 2 {
			m.cols = t.Shape[1]
		}
		m.at = make([]float32, m.rows*m.cols)
		for i := range m.at {
			m.at[i] = float32(int8(rest[i])) * t.Scale
		}
		rest = rest[len(m.at):]
		all[t.Name] = m
	}
	n := &Net{letters: []rune(head.Letters), number: map[rune]int{}, known: map[string]bool{}}
	for i, c := range n.letters {
		n.number[c] = i
	}
	n.small, n.out, n.outB = all["letters.weight"], all["out.weight"], all["out.bias"].at
	for i := range n.layers {
		end := string(rune('0' + i))
		n.layers[i] = layer{all["memory.weight_ih_l"+end], all["memory.weight_hh_l"+end], all["memory.bias_ih_l"+end].at, all["memory.bias_hh_l"+end].at}
	}
	zip, err := gzip.NewReader(bytes.NewReader(words))
	if err != nil {
		return nil, err
	}
	list, err := io.ReadAll(zip)
	if err != nil {
		return nil, err
	}
	for _, w := range strings.Fields(string(list)) {
		n.known[w] = true
	}
	return n, nil
}

// mind is what the network remembers of the letters it has read.
type mind [layers][]float32

func (n *Net) start() mind {
	var h mind
	for i := range h {
		h[i] = make([]float32, n.layers[i].back.cols)
	}
	return h
}

func (h mind) copy() mind {
	for i := range h {
		h[i] = append([]float32(nil), h[i]...)
	}
	return h
}

func sigmoid(x float32) float32 { return float32(1 / (1 + math.Exp(-float64(x)))) }

// read takes one letter and returns how likely each next letter is, before softmax.
func (n *Net) read(h *mind, letter int) []float32 {
	x := n.small.row(letter)
	for i, l := range n.layers {
		size := len(h[i])
		a, b := make([]float32, 3*size), make([]float32, 3*size)
		l.in.add(x, l.inB, a)
		l.back.add(h[i], l.backB, b)
		next := make([]float32, size)
		for j := range next {
			reset := sigmoid(a[j] + b[j])
			keep := sigmoid(a[size+j] + b[size+j])
			fresh := float32(math.Tanh(float64(a[2*size+j] + reset*b[2*size+j])))
			next[j] = (1-keep)*fresh + keep*h[i][j]
		}
		h[i], x = next, next
	}
	out := make([]float32, len(n.letters))
	n.out.add(x, n.outB, out)
	return out
}

func pick(scores []float32, heat float64, r *rand.Rand) int {
	top := float64(scores[0])
	for _, s := range scores {
		top = max(top, float64(s))
	}
	sum, share := 0.0, make([]float64, len(scores))
	for i, s := range scores {
		share[i] = math.Exp((float64(s) - top) / heat)
		if share[i] < 0.004 {
			share[i] = 0
		}
		sum += share[i]
	}
	left := r.Float64() * sum
	for i, p := range share {
		if left -= p; left < 0 {
			return i
		}
	}
	return len(share) - 1
}

// write goes on from h until the stop letter; ok is false if the text got too long.
func (n *Net) write(h *mind, scores []float32, stop rune, limit int, heat float64, r *rand.Rand) (string, []float32, bool) {
	var text strings.Builder
	for range limit {
		i := pick(scores, heat, r)
		c := n.letters[i]
		if c == stop {
			return text.String(), n.read(h, i), true
		}
		if c == '\n' || c == '>' {
			return "", nil, false
		}
		if c == ' ' && stop == '>' && !strings.Contains(text.String(), " ") && !thing(text.String()) {
			return "", nil, false // not about a thing: no use going on
		}
		text.WriteRune(c)
		scores = n.read(h, i)
	}
	return "", nil, false
}

// Joke makes up one definition and four words that are in no dictionary.
func (n *Net) Joke(r *rand.Rand) (Joke, bool) {
	h := n.start()
	text, scores, ok := n.write(&h, n.read(&h, n.number['\n']), '>', 90, 0.62, r)
	if !ok || !n.fine(text) {
		return Joke{}, false
	}
	var found []string
	for range 24 {
		again := h.copy()
		word, _, ok := n.write(&again, scores, '\n', 16, 0.95, r)
		if ok && n.new(word) && !near(word, found) {
			if found = append(found, word); len(found) == 4 {
				return Joke{capital(text), [4]string(found)}, true
			}
		}
	}
	return Joke{}, false
}

func capital(s string) string {
	c, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(c)) + s[size:]
}

// rude are roots that must not come up at a family table.
var rude = strings.Fields("хуй хуї хує хую пизд їба єба йоб єбл бляд блят сук сра гімн лайн мудак мудил шлюх курв жоп дуп підор підар педик педер член статев секс поло геніт вульв вагін проститу повія фалос згвалт ґвалт вбив убив смерт труп труна самогуб нарко євре жид циган негр москал кацап рос фашис нацис раса гомо лесб сперм матк кал фекал сеч онан мастурб еякул")

func clean(text string) bool {
	text = strings.ToLower(text)
	for _, root := range rude {
		if strings.Contains(text, root) {
			return false
		}
	}
	return true
}

func (n *Net) fine(text string) bool {
	letters, count := []rune(text), strings.Count(text, " ")
	first, _, _ := strings.Cut(text, " ")
	return len(letters) >= 28 && thing(first) && count >= 3 && clean(text) && !strings.ContainsAny(text, "0123456789") &&
		strings.Count(text, "«") == strings.Count(text, "»") && strings.Count(text, "(") == strings.Count(text, ")") &&
		!strings.HasSuffix(text, " і") && !strings.HasSuffix(text, "т. ін")
}

func (n *Net) new(word string) bool {
	size := utf8.RuneCountInString(word)
	return size >= 5 && size <= 14 && thing(word) && !n.known[word] && clean(word) && !strings.ContainsAny(word, " ,.;:()«»-–")
}

// thing says that a word looks like a noun: the game asks only about things.
func thing(word string) bool {
	for _, end := range []string{"ти", "тися", "ий", "ій", "ься", "ати", "ого", "но", "ні", "ять", "ути", "же", "ані"} {
		if strings.HasSuffix(word, end) {
			return false
		}
	}
	return !strings.HasPrefix(word, "прикм") && utf8.RuneCountInString(word) > 3
}

// near says that a word begins like one of the others: such a choice would be dull.
func near(word string, others []string) bool {
	for _, o := range others {
		a, b := []rune(word), []rune(o)
		if string(a[:4]) == string(b[:4]) {
			return true
		}
	}
	return false
}
