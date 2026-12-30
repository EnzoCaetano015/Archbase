package registry

import (
	"sync"

	registrydata "github.com/EnzoCaetano015/Archbase/registry"
)

var embeddedSource = sync.OnceValues(func() (Source, error) {
	source, err := newCatalogSource("official-embedded", registrydata.FS, true)
	if err != nil {
		return nil, err
	}
	return source, nil
})

func NewEmbeddedSource() (Source, error) {
	return embeddedSource()
}
