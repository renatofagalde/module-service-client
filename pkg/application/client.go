package application

import (
	"context"

	"github.com/renatofagalde/module-service-client/pkg/domain"
)

// Client e o usecase: resolve o host do servico e dispara a chamada.
// Depende so das interfaces (domain.Resolver, domain.Caller).
type Client struct {
	resolver domain.Resolver
	caller   domain.Caller
}

func NewClient(resolver domain.Resolver, caller domain.Caller) *Client {
	return &Client{resolver: resolver, caller: caller}
}

// Call resolve o servico e executa a request encaminhando o Meta.
// Erros: domain.ErrServiceNotRegistered / domain.ErrResolve (resolucao)
// e domain.ErrServiceUnavailable (transporte). Status 5xx volta no Response.
func (c *Client) Call(ctx context.Context, service string, req domain.Request, meta domain.Meta) (*domain.Response, error) {
	endpoint, err := c.resolver.Resolve(ctx, service)
	if err != nil {
		return nil, err
	}
	return c.caller.Do(ctx, endpoint, req, meta)
}
