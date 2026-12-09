package lakhua

import (
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"sync"
	"time"
)

const (
	minResolution     = 4
	maxResolution     = 5
	defaultResolution = maxResolution
)

//go:embed data/reverse_geo_*.json
var dataFS embed.FS

type ReverseGeoDataLoader struct {
	cache *storeCache
}

type storeCache struct {
	mu           sync.RWMutex
	stores       map[int]map[string]LocationDetails
	testOverride map[int]map[string]LocationDetails
}

func (d *ReverseGeoDataLoader) SetStoresForTesting(stores map[int]map[string]LocationDetails) {
	override := make(map[int]map[string]LocationDetails, len(stores))
	for res, store := range stores {
		override[res] = maps.Clone(store)
	}
	d.cache.mu.Lock()
	defer d.cache.mu.Unlock()
	d.cache.testOverride = override
}

func (d *ReverseGeoDataLoader) ClearStoreCache() {
	d.cache.mu.Lock()
	defer d.cache.mu.Unlock()
	d.cache.stores = nil
}

func (d *ReverseGeoDataLoader) store(resolution int, debug bool) map[string]LocationDetails {
	c := d.cache
	c.mu.RLock()
	override, overridden := c.testOverride[resolution]
	stores := c.stores
	c.mu.RUnlock()

	if overridden {
		if debug {
			fmt.Printf("[lakhua][debug] using test override store for r%d\n", resolution)
		}
		return override
	}
	if stores == nil {
		stores = c.loadAll(debug)
	}
	if debug {
		startedAt := time.Now()
		store := stores[resolution]
		fmt.Printf("[lakhua][debug] fetched in-memory store r%d in %.3fms\n", resolution, time.Since(startedAt).Seconds()*1000)
		return store
	}
	return stores[resolution]
}

func (c *storeCache) loadAll(debug bool) map[int]map[string]LocationDetails {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stores != nil {
		return c.stores
	}

	startedAt := time.Now()
	stores := make(map[int]map[string]LocationDetails, maxResolution-minResolution+1)
	for res := minResolution; res <= maxResolution; res++ {
		stores[res] = mustDecodeStore(res)
	}
	c.stores = stores
	if debug {
		fmt.Printf("[lakhua][debug] loaded all stores into memory in %.3fms\n", time.Since(startedAt).Seconds()*1000)
	}
	return stores
}

func mustDecodeStore(resolution int) map[string]LocationDetails {
	raw, err := dataFS.ReadFile(fmt.Sprintf("data/reverse_geo_%d.json", resolution))
	if err != nil {
		panic(fmt.Sprintf("lakhua: read embedded r%d data: %v", resolution, err))
	}
	var store map[string]LocationDetails
	if err := json.Unmarshal(raw, &store); err != nil {
		panic(fmt.Sprintf("lakhua: decode embedded r%d data: %v", resolution, err))
	}
	return store
}
