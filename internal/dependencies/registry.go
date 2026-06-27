package dependencies

import "strings"

// Registry przechowuje mapę zarejestrowanych dostawców narzędzi.
type Registry struct {
	providers map[string]Provider
}

// NewRegistry tworzy nowy, pusty rejestr dostawców.
//
// Zwraca:
//   - wskaźnik do nowego Registry
func NewRegistry() *Registry {
	return &Registry{providers: map[string]Provider{}}
}

// Register rejestruje dostawcę w rejestrze pod nazwą zwracaną przez metodę Provider.Name().
//
// Parametry:
//   - provider: dostawca do rejestracji
func (r *Registry) Register(provider Provider) {
	r.providers[strings.ToLower(provider.Name())] = provider
}

// Get zwraca dostawcę dla podanej nazwy narzędzia (case-insensitive).
//
// Parametry:
//   - name: nazwa narzędzia
//
// Zwraca:
//   - dostawca i true jeśli znaleziony
//   - nil i false w przeciwnym razie
func (r *Registry) Get(name string) (Provider, bool) {
	p, ok := r.providers[strings.ToLower(name)]
	return p, ok
}

// Names zwraca listę nazw wszystkich zarejestrowanych dostawców.
//
// Zwraca:
//   - lista nazw narzędzi
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}


