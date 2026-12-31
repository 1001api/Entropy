package jobs

import (
	"time"

	"entropy/internal/store"
)

type resident struct {
	localVisitor
	sleeping *sleeping
}

// Keep the original interface values, including json.Number on restart.
// Nonstandard namespaces and active sessions keep the full representation.
type sleeping struct {
	state    store.LocalUser
	identity [5]any
	traits   [6]any
	memory   map[string]any
	history  []lastAction
}

type lastAction struct {
	name string
	at   time.Time
}

var identityKeys = [...]string{"id", "name", "city", "email", "password"}
var traitKeys = [...]string{"curiosity", "patience", "impulsiveness", "engagement", "sociability", "consistency"}

func unpack(keys []string, values []any) map[string]any {
	m := make(map[string]any, len(keys))
	for i, k := range keys {
		m[k] = values[i]
	}
	return m
}

func pack(m map[string]any, keys []string, values []any) bool {
	if len(m) != len(keys) {
		return false
	}
	for i, k := range keys {
		v, ok := m[k]
		if !ok {
			return false
		}
		values[i] = v
	}
	return true
}

func (v *resident) store(u *store.LocalUser) {
	if u.User.Churned {
		*v = resident{}
		return
	}
	v.user = u
	if u.User.Active || v.pending != nil || len(u.User.Vars) != 4 || u.User.History == nil || u.User.Blocked == nil || len(u.User.Blocked) > 0 {
		return
	}
	vars := u.User.Vars
	session, _ := vars["session"].(map[string]any)
	memory, _ := vars["memory"].(map[string]any)
	if session == nil || len(session) != 0 || memory == nil {
		return
	}
	identity, _ := vars["user"].(map[string]any)
	traits, _ := vars["traits"].(map[string]any)
	s := &sleeping{state: *u}
	if !pack(identity, identityKeys[:], s.identity[:]) || !pack(traits, traitKeys[:], s.traits[:]) {
		return
	}
	if len(memory) > 0 {
		s.memory = memory
	}
	if len(u.User.History) > 0 {
		s.history = make([]lastAction, 0, len(u.User.History))
		for name, at := range u.User.History {
			s.history = append(s.history, lastAction{name, at})
		}
	}
	s.state.User.Vars = nil
	s.state.User.History = nil
	s.state.User.Blocked = nil
	v.user, v.sleeping = nil, s
}

func (v *resident) load() *localVisitor {
	if s := v.sleeping; s != nil {
		u := s.state
		if s.memory == nil {
			s.memory = map[string]any{}
		}
		u.User.Vars = map[string]any{"memory": s.memory, "session": map[string]any{}, "user": unpack(identityKeys[:], s.identity[:]), "traits": unpack(traitKeys[:], s.traits[:])}
		u.User.Blocked = map[string]bool{}
		u.User.History = make(map[string]time.Time, len(s.history))
		for _, a := range s.history {
			u.User.History[a.name] = a.at
		}
		v.user, v.sleeping = &u, nil
	}
	return &v.localVisitor
}
