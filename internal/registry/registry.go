package registry

import (
	"tvm/internal/dependencies"
	"tvm/internal/dependencies/gradle"
	"tvm/internal/dependencies/java"
	"tvm/internal/dependencies/maven"
	"tvm/internal/dependencies/node"
)

// DefaultRegistry zwraca rejestr z domyślnie obsługiwanymi narzędziami (node, java, maven, gradle).
//
// Zwraca:
//   - rejestr z domyślnymi dostawcami
func DefaultRegistry() *dependencies.Registry {
	r := dependencies.NewRegistry()
	r.Register(node.Provider{})
	r.Register(java.Provider{})
	r.Register(maven.Provider{})
	r.Register(gradle.Provider{})
	return r
}
