package conditioncatalog

type Cache struct{ values map[string][]byte }

func NewCache() *Cache { return &Cache{values: make(map[string][]byte)} }

// Put 存入 value 的副本，使快照独立于调用方后续对原切片的修改，
// 也独立于 Decoder 复用 buffer 带来的别名。
func (c *Cache) Put(key string, value []byte) {
	out := make([]byte, len(value))
	copy(out, value)
	c.values[key] = out
}

// Get 返回已存快照的副本，调用方对返回值的修改不会写回缓存。
func (c *Cache) Get(key string) []byte {
	v := c.values[key]
	if v == nil {
		return nil
	}
	out := make([]byte, len(v))
	copy(out, v)
	return out
}
