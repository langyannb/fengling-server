package httpapi

import (
	"fmt"
	"sort"
)

// AuthMode says how the dispatcher guards an action.
type AuthMode int

const (
	// AuthNone is public.
	AuthNone AuthMode = iota
	// AuthOptional resolves a token when present but never rejects.
	AuthOptional
	// AuthRequired rejects anonymous requests with 401 登录已失效.
	AuthRequired
)

// HandlerFunc is a domain handler. Returning *APIError or any error produces
// the {code,msg} envelope; a nil return requires having called c.OK.
type HandlerFunc func(*Ctx) error

// ActionSpec is the generated metadata for one of the 135 operations.
type ActionSpec struct {
	Name  string
	Auth  AuthMode
	Admin bool
}

// Action is a registered action with its handler.
type Action struct {
	ActionSpec
	Handler     HandlerFunc
	Implemented bool
}

// Registry is the single dispatch table: one entry per action, no switch.
type Registry struct {
	m map[string]*Action
}

// NewRegistry seeds every action from the OpenAPI contract as a 501 stub.
func NewRegistry() *Registry {
	r := &Registry{m: make(map[string]*Action, len(actionTable))}
	for _, spec := range actionTable {
		if _, dup := r.m[spec.Name]; dup {
			panic("duplicate action in contract: " + spec.Name)
		}
		r.m[spec.Name] = &Action{ActionSpec: spec}
	}
	return r
}

// Register attaches a handler to an existing contract action. Registering a
// name that is not in the OpenAPI document is a programming error and panics.
func (r *Registry) Register(name string, h HandlerFunc) {
	a, ok := r.m[name]
	if !ok {
		panic("action not in OpenAPI contract: " + name)
	}
	if a.Implemented {
		panic("action registered twice: " + name)
	}
	a.Handler = h
	a.Implemented = true
}

// Get returns an action or nil.
func (r *Registry) Get(name string) *Action { return r.m[name] }

// Actions returns every action sorted by name.
func (r *Registry) Actions() []*Action {
	out := make([]*Action, 0, len(r.m))
	for _, a := range r.m {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Stats reports implemented vs total registration coverage.
func (r *Registry) Stats() (implemented, total int) {
	for _, a := range r.m {
		if a.Implemented {
			implemented++
		}
	}
	return implemented, len(r.m)
}

// Unimplemented lists the actions still returning 501.
func (r *Registry) Unimplemented() []string {
	var out []string
	for _, a := range r.Actions() {
		if !a.Implemented {
			out = append(out, a.Name)
		}
	}
	return out
}

func (r *Registry) String() string {
	impl, total := r.Stats()
	return fmt.Sprintf("%d/%d actions implemented", impl, total)
}
