package domain

import "context"

// Resolver resolve o nome de um servico para seu Endpoint (a "repository").
type Resolver interface {
	Resolve(ctx context.Context, service string) (Endpoint, error)
}

// Caller executa a chamada HTTP a um Endpoint ja resolvido.
type Caller interface {
	Do(ctx context.Context, endpoint Endpoint, req Request, meta Meta) (*Response, error)
}
