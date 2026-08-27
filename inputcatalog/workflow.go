package inputcatalog

type Cache struct { values map[string][]byte }

func NewCache() *Cache { return &Cache{values: make(map[string][]byte)} }

func (c *Cache) Put(key string, value []byte) {
    cp := make([]byte, len(value))
    copy(cp, value)
    c.values[key] = cp
}

func (c *Cache) Get(key string) []byte {
    v, ok := c.values[key]
    if !ok {
        return nil
    }
    cp := make([]byte, len(v))
    copy(cp, v)
    return cp
}
