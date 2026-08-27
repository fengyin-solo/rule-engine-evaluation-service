package rulecatalog

type Cache struct{ values map[string][]byte }

func NewCache() *Cache { return &Cache{values: make(map[string][]byte)} }

func (c *Cache) Put(key string, value []byte) {
    dup := make([]byte, len(value))
    copy(dup, value)
    c.values[key] = dup
}

func (c *Cache) Get(key string) []byte {
    v, ok := c.values[key]
    if !ok {
        return nil
    }
    out := make([]byte, len(v))
    copy(out, v)
    return out
}
