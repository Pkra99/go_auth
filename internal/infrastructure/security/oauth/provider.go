package oauth

import (
	"context"
)

type UserInfo struct {
	ID       string
	Email    string
	Name     string
	Picture  string
	Provider string
}

type Provider interface {
	GetAuthUrl(state string) string
	ExchangeCode(ctx context.Context, code string) (*UserInfo, error)
	GetProviderName() string
}

type ProviderRegistry struct {
	providers map[string]Provider
}

func NewProviderRegistry() *ProviderRegistry {
	return &ProviderRegistry{
		providers: make(map[string]Provider),
	}
}

// Add provider to map using GetProviderName() as key
func (r *ProviderRegistry) Register(provider Provider) {
	r.providers[provider.GetProviderName()] = provider
}

// Get returns a provider by name
func (r *ProviderRegistry) Get(name string) (Provider, bool) {
	p, ok := r.providers[name]
	return p, ok
}
