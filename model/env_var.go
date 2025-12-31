package model

type EnvVar struct {
	key    string
	value  string
	source string
}

func NewEnvVar(key, value, source string) *EnvVar {
	return &EnvVar{key, value, source}
}

func (e *EnvVar) GetKey() string {
	return e.key
}

func (e *EnvVar) GetValue() string {
	return e.value
}

func (e *EnvVar) GetSource() string {
	return e.source
}
