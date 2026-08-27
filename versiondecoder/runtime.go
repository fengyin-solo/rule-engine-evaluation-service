package versiondecoder

type Decoder struct{ buffer []byte }

func NewDecoder() *Decoder { return &Decoder{buffer: make([]byte, 0, 64)} }

// Decode 将 value 解码为独立的内容切片返回。
// 每次调用都生成独立的底层数组，避免多次解码结果之间共享内存。
func (d *Decoder) Decode(value string) []byte {
	out := make([]byte, len(value))
	copy(out, value)
	d.buffer = out
	return out
}
