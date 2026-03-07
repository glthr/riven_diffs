package convert

import "encoding/binary"

type byteReader struct {
	data []byte
	pos  int
}

func (r *byteReader) readByte() byte {
	if r.pos >= len(r.data) {
		return 0
	}
	b := r.data[r.pos]
	r.pos++
	return b
}

func (r *byteReader) readUint16BE() uint16 {
	if r.pos+1 >= len(r.data) {
		r.pos = len(r.data)
		return 0
	}
	val := binary.BigEndian.Uint16(r.data[r.pos : r.pos+2])
	r.pos += 2
	return val
}

func (r *byteReader) remaining() []byte {
	if r.pos >= len(r.data) {
		return nil
	}
	return r.data[r.pos:]
}
