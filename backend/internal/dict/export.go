package dict

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Each visita le parole in ordine alfabetico (gli archi di ogni nodo sono ordinati per lettera).
func (t *Trie) Each(fn func(w []byte)) {
	buf := make([]byte, 0, 32)
	var walk func(n Node)
	walk = func(n Node) {
		if t.terminal[n] {
			fn(buf)
		}
		start := t.first[n]
		for i := start; i < start+int32(t.count[n]); i++ {
			buf = append(buf, t.edgeChar[i])
			walk(Node(t.edgeNode[i]))
			buf = buf[:len(buf)-1]
		}
	}
	walk(Root)
}

// Export è l'elenco delle parole pronto da scaricare: il client lo usa per dare subito il
// verdetto su una parola, mentre il server resta l'unico arbitro del punteggio.
// Formato: parole A-Z ordinate, una per riga, compresse con gzip una volta sola all'avvio.
type Export struct {
	gz    []byte
	tag   string
	words int
}

// NewExport prepara l'elenco compresso di t.
func NewExport(t *Trie) (*Export, error) {
	var b bytes.Buffer
	zw, err := gzip.NewWriterLevel(&b, gzip.DefaultCompression)
	if err != nil {
		return nil, err
	}
	nl := []byte{'\n'}
	t.Each(func(w []byte) {
		_, _ = zw.Write(w)
		_, _ = zw.Write(nl)
	})
	if err := zw.Close(); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(b.Bytes())
	return &Export{gz: b.Bytes(), tag: `"` + base64.RawURLEncoding.EncodeToString(sum[:12]) + `"`, words: t.Len()}, nil
}

// Size è la dimensione compressa in byte.
func (e *Export) Size() int { return len(e.gz) }

// ServeHTTP invia l'elenco (compresso se il client accetta gzip) con ETag stabile.
func (e *Export) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("ETag", e.tag)
	h.Set("Cache-Control", "private, no-cache")
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("X-Plof-Words", strconv.Itoa(e.words))
	h.Add("Vary", "Accept-Encoding")
	if inm := r.Header.Get("If-None-Match"); inm != "" && strings.Contains(inm, strings.Trim(e.tag, `"`)) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		h.Set("Content-Length", strconv.Itoa(len(e.gz)))
		_, _ = w.Write(e.gz)
		return
	}
	zr, err := gzip.NewReader(bytes.NewReader(e.gz))
	if err != nil {
		http.Error(w, "dict", http.StatusInternalServerError)
		return
	}
	_, _ = io.Copy(w, zr)
}
