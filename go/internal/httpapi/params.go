package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Params reproduces param()'s precedence: JSON body > POST form > query.
type Params struct {
	body  map[string]any
	form  url.Values
	query url.Values
}

func newParams(r *http.Request) *Params {
	p := &Params{query: r.URL.Query(), form: url.Values{}}
	if r.Body == nil {
		return p
	}
	if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
		// Multipart bodies belong to the upload handlers: reading them here would
		// consume/truncate the file stream. ParseMultipartForm reads them later.
		if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/") {
			return p
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		if err == nil && len(raw) > 0 {
			// api.php json_decodes php://input without looking at Content-Type,
			// so accept a JSON body even when the header says text/plain.
			var m map[string]any
			if json.Unmarshal(raw, &m) == nil {
				p.body = m
				return p
			}
			r.Body = io.NopCloser(bytes.NewReader(raw))
		}
		_ = r.ParseForm()
		p.form = r.PostForm
	}
	return p
}

// Object returns the JSON body object, or an empty map. player_report needs
// the whole body because field names are aliased by player_normalize.
func (p *Params) Object() map[string]any {
	if p.body == nil {
		return map[string]any{}
	}
	return p.body
}

// Has reports whether the parameter was submitted at all (has_param()).
func (p *Params) Has(key string) bool {
	if _, ok := p.body[key]; ok {
		return true
	}
	if _, ok := p.form[key]; ok {
		return true
	}
	_, ok := p.query[key]
	return ok
}

// Get returns the raw value; callers do their own type conversion.
func (p *Params) Get(key string) (any, bool) {
	if v, ok := p.body[key]; ok {
		return v, true
	}
	if vs, ok := p.form[key]; ok && len(vs) > 0 {
		return vs[0], true
	}
	if vs, ok := p.query[key]; ok && len(vs) > 0 {
		return vs[0], true
	}
	return nil, false
}

// String is the relaxed string conversion param() effectively performs in PHP.
func (p *Params) String(key, def string) string {
	v, ok := p.Get(key)
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "1"
		}
		return "0"
	case json.Number:
		return t.String()
	}
	return def
}

// Int mirrors (int)param(...).
func (p *Params) Int(key string, def int) int {
	v, ok := p.Get(key)
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case json.Number:
		n, _ := t.Int64()
		return int(n)
	case string:
		n, err := strconv.Atoi(t)
		if err != nil {
			return def
		}
		return n
	case bool:
		if t {
			return 1
		}
		return 0
	}
	return def
}

// Int64 is Int for ids wider than 32 bits.
func (p *Params) Int64(key string, def int64) int64 {
	v, ok := p.Get(key)
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case float64:
		return int64(t)
	case int64:
		return t
	case json.Number:
		n, _ := t.Int64()
		return n
	case string:
		n, err := strconv.ParseInt(t, 10, 64)
		if err != nil {
			return def
		}
		return n
	}
	return def
}
