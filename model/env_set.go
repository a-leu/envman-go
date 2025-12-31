package model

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

func (e *EnvSet) GetVars() map[string]*EnvVar {
	return e.vars
}

func (e *EnvSet) GetKeys() []string {
	return e.keys
}
