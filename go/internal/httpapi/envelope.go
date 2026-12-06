package httpapi

import (
	"encoding/json"
	"net/http"
)

type okEnvelope struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

type errEnvelope struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	// PHP uses JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES; keep HTML
	// characters readable too so message text is byte-comparable in tests.
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// writeOK always includes data, even when it is nil.
func writeOK(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, okEnvelope{Code: 0, Msg: "", Data: data})
}

// writeError omits data, matching json_error().
func writeError(w http.ResponseWriter, err *APIError) {
	writeJSON(w, statusForCode(err.Code), errEnvelope{Code: err.Code, Msg: err.Msg})
}
