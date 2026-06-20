package noredirect

import (
	"context"
	"net/http"

	"github.com/pucora/lura/v2/config"
	"github.com/pucora/lura/v2/transport/http/client"
)

const Namespace = "github.com/pucora/pucora-no-redirect"

// NewHTTPClient returns a HTTP client that does not follow redirects if the backend has "no_redirect": true
func NewHTTPClient(cfg *config.Backend, next client.HTTPClientFactory) client.HTTPClientFactory {
	return func(ctx context.Context) *http.Client {
		c := next(ctx)

		if cfg == nil || len(cfg.ExtraConfig) == 0 {
			return c
		}

		v, ok := cfg.ExtraConfig[Namespace]
		if !ok {
			return c
		}

		noRedirect := true

		switch val := v.(type) {
		case bool:
			noRedirect = val
		case map[string]interface{}:
			if b, ok := val["no_redirect"].(bool); ok {
				noRedirect = b
			}
		}

		if noRedirect {
			c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			}
		}

		return c
	}
}
