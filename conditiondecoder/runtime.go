package conditiondecoder

type Decoder struct{ buffer []byte }

func NewDecoder() *Decoder { return &Decoder{buffer: make([]byte, 0, 64)} }

// Decode 返回 value 的独立字节快照。内部 buffer 仅作草稿复用以减少分配，
// 但必须返回副本——否则下一次 Decode 会通过共享底层数组覆盖前一次的结果。
func (d *Decoder) Decode(value string) []byte {
	d.buffer = append(d.buffer[:0], value...)
	out := make([]byte, len(d.buffer))
	copy(out, d.buffer)
	return out
}
