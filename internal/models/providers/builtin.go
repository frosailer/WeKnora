package providers

import "github.com/Tencent/WeKnora/internal/models/internal/configcopy"

// Builtins returns independent provider definitions without registering global state.
//
// Deployment customization: only the catch-all OpenAI-compatible vendor
// ("自定义 (OpenAI 兼容接口)") is exposed. Every model is configured through a
// base URL + API key, so the other vendor presets add dropdown noise without
// changing behaviour. Rows that still name a removed vendor keep working:
// Resolve degrades unknown providers to the generic OpenAI-compatible baseline.
func Builtins() []*Definition {
	return configcopy.Clone([]*Definition{
		newGenericProvider(),
	})
}
