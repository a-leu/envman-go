package model

type EnvVar struct {
	key   string
	value string
}

func NewEnvVar(key, value string) *EnvVar {
	return &EnvVar{key, value}
}
