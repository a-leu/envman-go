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

func (e *EnvSet) Get(key string) *EnvVar {
	return e.vars[key]
}

func (e *EnvSet) GetKeys() []string {
	return e.keys
}

// Compare compares this EnvSet with another and returns the differences
func (e *EnvSet) Compare(other *EnvSet) *ComparisonResult {
	result := &ComparisonResult{}

	otherVars := other.GetVars()

	// Check keys in this set
	for _, key := range e.keys {
		if otherVar, exists := otherVars[key]; exists {
			if e.vars[key].GetValue() != otherVar.GetValue() {
				result.Different = append(result.Different, DiffEntry{
					Key:    key,
					Value1: e.vars[key].GetValue(),
					Value2: otherVar.GetValue(),
				})
			}
		} else {
			result.OnlyInFirst = append(result.OnlyInFirst, e.vars[key])
		}
	}

	// Check keys only in other set
	for _, key := range other.GetKeys() {
		if _, exists := e.vars[key]; !exists {
			result.OnlyInSecond = append(result.OnlyInSecond, otherVars[key])
		}
	}

	return result
}
