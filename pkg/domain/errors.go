package domain

import "errors"

var (
	// ErrServiceNotRegistered: servico nao existe na service-registry.
	ErrServiceNotRegistered = errors.New("service not registered")
	// ErrResolve: falha ao consultar a service-registry (ex: Dynamo fora).
	ErrResolve = errors.New("service registry resolve failed")
	// ErrServiceUnavailable: alvo nao respondeu (timeout, conexao).
	// Nao confundir com 5xx, que volta como Response normal.
	ErrServiceUnavailable = errors.New("service unavailable")
)
