package geo

import "fmt"

// New builds the Provider selected by config: "" or "simple", or "osrm".
func New(kind, osrmURL string) (Provider, error) {
	switch kind {
	case "", "simple":
		return NewSimpleGridAdapter(), nil
	case "osrm":
		if osrmURL == "" {
			return nil, fmt.Errorf("geo: osrm provider requires a URL")
		}
		return NewOSRMAdapter(osrmURL, nil), nil
	default:
		return nil, fmt.Errorf("geo: unknown provider %q", kind)
	}
}
