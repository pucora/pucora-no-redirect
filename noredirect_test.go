package noredirect

import (
	"context"
	"net/http"
	"testing"

	"github.com/pucora/lura/v2/config"
)

func TestNewHTTPClient(t *testing.T) {
	dummyFactory := func(_ context.Context) *http.Client {
		return &http.Client{}
	}

	cases := []struct {
		name       string
		cfg        *config.Backend
		isRedirect bool // whether it should redirect (true) or block redirect (false)
	}{
		{
			name:       "nil backend",
			cfg:        nil,
			isRedirect: true,
		},
		{
			name:       "empty extra config",
			cfg:        &config.Backend{},
			isRedirect: true,
		},
		{
			name:       "missing namespace",
			cfg:        &config.Backend{ExtraConfig: map[string]interface{}{}},
			isRedirect: true,
		},
		{
			name: "namespace false",
			cfg: &config.Backend{
				ExtraConfig: map[string]interface{}{
					Namespace: map[string]interface{}{"no_redirect": false},
				},
			},
			isRedirect: true,
		},
		{
			name: "namespace true inside struct",
			cfg: &config.Backend{
				ExtraConfig: map[string]interface{}{
					Namespace: map[string]interface{}{"no_redirect": true},
				},
			},
			isRedirect: false,
		},
		{
			name: "namespace true bool direct",
			cfg: &config.Backend{
				ExtraConfig: map[string]interface{}{
					Namespace: true,
				},
			},
			isRedirect: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := NewHTTPClient(tc.cfg, dummyFactory)
			client := f(context.Background())

			if tc.isRedirect {
				if client.CheckRedirect != nil {
					t.Errorf("Expected nil CheckRedirect (default behavior), got func")
				}
			} else {
				if client.CheckRedirect == nil {
					t.Errorf("Expected custom CheckRedirect, got nil")
				} else {
					err := client.CheckRedirect(nil, nil)
					if err != http.ErrUseLastResponse {
						t.Errorf("Expected http.ErrUseLastResponse, got %v", err)
					}
				}
			}
		})
	}
}
