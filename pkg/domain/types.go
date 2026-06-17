package domain

import (
	"encoding/json"
	"net/http"
)

// Endpoint e o resultado da resolucao de um servico na service-registry.
type Endpoint struct {
	Service string
	BaseURL string
}

// Request descreve a chamada. O Path e dono do consumidor (ex: /pes/persons/batch).
type Request struct {
	Method string
	Path   string
	Body   []byte
}

// Meta carrega o contexto a encaminhar ao servico alvo.
// Struct propria pra nao acoplar este modulo ao module-header2object.
type Meta struct {
	Authorization string
	CorrelationID string
	CompanyID     string
	UserID        string
}

// Response e a resposta crua de uma chamada concluida.
// Status 5xx volta aqui normalmente; quem decide a regra e o consumidor.
type Response struct {
	StatusCode int
	Body       []byte
	Header     http.Header
}

func (r *Response) DecodeJSON(v any) error {
	return json.Unmarshal(r.Body, v)
}
