package model

import "fmt"

type EnvSet struct {
	vars map[string]*EnvVar
	keys []string // needed for ordered list
}

func NewEnvSet() *EnvSet {
	return &EnvSet{vars: make(map[string]*EnvVar)}
}

func (e *EnvSet) Set(envVar *EnvVar) {
	if _, exists := e.vars[envVar.key]; !exists {
		e.keys = append(e.keys, envVar.key)
	}
	e.vars[envVar.key] = envVar
}

func (e *EnvSet) PrintOrderedList() {
	for _, key := range e.keys {
		fmt.Printf("%s%c%s\n", key, '=', e.vars[key].value)
	}
}
