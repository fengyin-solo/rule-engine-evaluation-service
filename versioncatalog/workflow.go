package versioncatalog

// Cache 缓存版本标识内容。每个键对应的值都持有独立的副本，
// 以避免外部修改或解码器复用同一底层数组导致缓存被污染。
type Cache struct{ values map[string][]byte }

func NewCache() *Cache { return &Cache{values: make(map[string][]byte)} }

// Put 存入 value 的独立副本，避免调用方继续修改原切片时影响缓存。
func (c *Cache) Put(key string, value []byte) {
	stored := make([]byte, len(value))
	copy(stored, value)
	c.values[key] = stored
}

// Get 返回缓存内容的副本，避免外部修改返回值时污染缓存。
func (c *Cache) Get(key string) []byte {
	value, ok := c.values[key]
	if !ok {
		return nil
	}
	out := make([]byte, len(value))
	copy(out, value)
	return out
}
