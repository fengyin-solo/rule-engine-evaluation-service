package actiondecoder

// Decoder parses action parameters. It reuses an internal buffer for efficiency,
// but the slice returned by Decode is always an independent copy so that later
// decodes (or caller mutations) can never bleed into a previously returned result.
type Decoder struct { buffer []byte }

func NewDecoder() *Decoder { return &Decoder{buffer: make([]byte, 0, 64)} }

// Decode parses a group of action parameters. The internal buffer is reused for
// efficiency, but the returned slice is detached from it: two equal-length groups
// decoded in sequence must not share underlying storage, and the second group must
// never overwrite the first group's contents.
func (d *Decoder) Decode(value string) []byte {
    d.buffer = append(d.buffer[:0], value...)
    // Hand the caller an independent copy so the reusable buffer stays private.
    out := make([]byte, len(d.buffer))
    copy(out, d.buffer)
    return out
}
