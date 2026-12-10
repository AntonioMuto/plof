package dict

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Node identifica un nodo del trie. La radice è Root.
type Node int32

// Root è la radice di ogni Trie.
const Root Node = 0

// Trie è un trie immutabile in array piatti: per ogni nodo, gli archi uscenti stanno
// contigui in edgeChar/edgeNode a partire da first[n], ordinati per lettera.
// Con ~220.000 parole occupa una decina di MB, contro le centinaia di un trie a puntatori.
type Trie struct {
	first    []int32
	count    []uint8
	terminal []bool
	edgeChar []byte
	edgeNode []int32
	words    int
}

// Next segue l'arco con la lettera c (A-Z) dal nodo n.
func (t *Trie) Next(n Node, c byte) (Node, bool) {
	start := t.first[n]
	for i := start; i < start+int32(t.count[n]); i++ {
		switch ec := t.edgeChar[i]; {
		case ec == c:
			return Node(t.edgeNode[i]), true
		case ec > c:
			return 0, false
		}
	}
	return 0, false
}

// Walk segue tutte le lettere di s a partire da n.
func (t *Trie) Walk(n Node, s string) (Node, bool) {
	for i := 0; i < len(s); i++ {
		var ok bool
		if n, ok = t.Next(n, s[i]); !ok {
			return 0, false
		}
	}
	return n, true
}

// Terminal dice se il percorso fino a n forma una parola.
func (t *Trie) Terminal(n Node) bool { return t.terminal[n] }

// Contains dice se w (già normalizzata, A-Z) è nel dizionario.
func (t *Trie) Contains(w string) bool {
	n, ok := t.Walk(Root, w)
	return ok && t.terminal[n]
}

// Len è il numero di parole.
func (t *Trie) Len() int { return t.words }

// Nodes è il numero di nodi (utile per stimare la memoria).
func (t *Trie) Nodes() int { return len(t.first) }

// Builder costruisce un Trie. Non è sicuro per l'uso concorrente.
type Builder struct {
	root  bnode
	words int
}

type bnode struct {
	edges []bedge // ordinati per lettera
	term  bool
}

type bedge struct {
	c byte
	n *bnode
}

// Add inserisce una parola già normalizzata (solo A-Z). Restituisce false se era già presente
// o se contiene caratteri non validi.
func (b *Builder) Add(w string) bool {
	if w == "" {
		return false
	}
	n := &b.root
	for i := 0; i < len(w); i++ {
		c := w[i]
		if c < 'A' || c > 'Z' {
			return false
		}
		j := 0
		for j < len(n.edges) && n.edges[j].c < c {
			j++
		}
		if j < len(n.edges) && n.edges[j].c == c {
			n = n.edges[j].n
			continue
		}
		child := &bnode{}
		n.edges = append(n.edges, bedge{})
		copy(n.edges[j+1:], n.edges[j:])
		n.edges[j] = bedge{c: c, n: child}
		n = child
	}
	if n.term {
		return false
	}
	n.term = true
	b.words++
	return true
}

// Build produce il Trie compatto. Il Builder può essere scartato dopo.
func (b *Builder) Build() *Trie {
	t := &Trie{words: b.words}
	var visit func(n *bnode) int32
	visit = func(n *bnode) int32 {
		id := int32(len(t.first))
		t.first = append(t.first, int32(len(t.edgeChar)))
		t.count = append(t.count, uint8(len(n.edges)))
		t.terminal = append(t.terminal, n.term)
		base := len(t.edgeChar)
		for _, e := range n.edges {
			t.edgeChar = append(t.edgeChar, e.c)
			t.edgeNode = append(t.edgeNode, 0)
		}
		for i, e := range n.edges {
			t.edgeNode[base+i] = visit(e.n)
		}
		return id
	}
	visit(&b.root)
	return t
}

// LoadOptions filtra le parole lette da un elenco.
type LoadOptions struct {
	MinLen int // lunghezza minima in lettere (default 3)
	MaxLen int // lunghezza massima in lettere (default 25: una griglia ha 25 tessere, QU vale 2)
}

// LoadStats riassume il caricamento.
type LoadStats struct {
	Lines, Added, Duplicates, Rejected, OutOfRange int
}

// Load legge un elenco di parole, una per riga. Le righe vuote e quelle che iniziano con
// '#' vengono ignorate; le parole vengono normalizzate con Normalize.
func Load(r io.Reader, opt LoadOptions) (*Trie, LoadStats, error) {
	if opt.MinLen == 0 {
		opt.MinLen = 3
	}
	if opt.MaxLen == 0 {
		opt.MaxLen = 25
	}
	var (
		b  Builder
		st LoadStats
	)
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		st.Lines++
		w, ok := Normalize(line)
		switch {
		case !ok:
			st.Rejected++
		case len(w) < opt.MinLen || len(w) > opt.MaxLen:
			st.OutOfRange++
		case !b.Add(w):
			st.Duplicates++
		default:
			st.Added++
		}
	}
	if err := sc.Err(); err != nil {
		return nil, st, fmt.Errorf("dict: lettura elenco: %w", err)
	}
	return b.Build(), st, nil
}

// FromWords costruisce un Trie da parole in memoria (comodo nei test).
func FromWords(words ...string) *Trie {
	var b Builder
	for _, w := range words {
		if n, ok := Normalize(w); ok {
			b.Add(n)
		}
	}
	return b.Build()
}
