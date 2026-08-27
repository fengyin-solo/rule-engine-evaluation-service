package actioncatalog

// Cache stores action parameters keyed by name. Both Put and Get work on
// independent copies of the byte slice so the cache never shares underlying
// storage with a caller: a stored value cannot be reverse-modified through a
// query result, nor can mutating the source slice after a Put corrupt it.
type Cache struct { values map[string][]byte }

func NewCache() *Cache { return &Cache{values: make(map[string][]byte)} }

// Put stores an independent copy of value, detaching it from the caller's slice.
func (c *Cache) Put(key string, value []byte) {
	stored := make([]byte, len(value))
	copy(stored, value)
	c.values[key] = stored
}

// Get returns an independent copy of the stored value, so the cache's internal
// storage stays private even if the caller mutates the returned slice.
func (c *Cache) Get(key string) []byte {
	v, ok := c.values[key]
	if !ok {
		return nil
	}
	out := make([]byte, len(v))
	copy(out, v)
	return out
}
