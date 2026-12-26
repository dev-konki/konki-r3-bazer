package auditoria

import (
	"encoding/json"
	"reflect"
)

// Diferencas devolve só os campos que mudaram, com os nomes que têm no JSON. Vazias se nada mudou.
func Diferencas(de, para any) (antes, depois map[string]any, err error) {
	a, err := campos(de)
	if err != nil {
		return nil, nil, err
	}
	b, err := campos(para)
	if err != nil {
		return nil, nil, err
	}
	antes, depois = map[string]any{}, map[string]any{}
	for k := range b {
		if !reflect.DeepEqual(a[k], b[k]) {
			antes[k], depois[k] = a[k], b[k]
		}
	}
	return antes, depois, nil
}

func campos(v any) (m map[string]any, err error) {
	texto, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return m, json.Unmarshal(texto, &m)
}
