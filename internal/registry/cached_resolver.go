package registry

import (
	"context"
	"sync"

	"github.com/renatofagalde/module-service-client/pkg/domain"
)

// cachedResolver guarda os endpoints em memoria. Lazy: resolve no primeiro
// acesso por servico e cacheia. Nao cacheia erro, entao um soluco no Dynamo
// nao brica o servico. E o singleton: o consumidor cria UMA instancia no boot.
type cachedResolver struct {
	inner domain.Resolver
	mu    sync.RWMutex
	cache map[string]domain.Endpoint
}

func NewCachedResolver(inner domain.Resolver) domain.Resolver {
	return &cachedResolver{
		inner: inner,
		cache: make(map[string]domain.Endpoint),
	}
}

func (c *cachedResolver) Resolve(ctx context.Context, service string) (domain.Endpoint, error) {
	c.mu.RLock()
	endpoint, ok := c.cache[service]
	c.mu.RUnlock()
	if ok {
		return endpoint, nil
	}

	endpoint, err := c.inner.Resolve(ctx, service)
	if err != nil {
		return domain.Endpoint{}, err
	}

	c.mu.Lock()
	c.cache[service] = endpoint
	c.mu.Unlock()

	return endpoint, nil
}
