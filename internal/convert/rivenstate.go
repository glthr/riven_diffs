package convert

import "fmt"

type rivenState struct {
	input []byte
	pos   int
	out   []byte
	dst   int
}

func (s *rivenState) writeByte(val byte) error {
	if s.dst >= len(s.out) {
		return fmt.Errorf("riven pack overflow")
	}
	s.out[s.dst] = val
	s.dst++
	return nil
}

func (s *rivenState) readByte() (byte, error) {
	if s.pos >= len(s.input) {
		return 0, fmt.Errorf("riven pack unexpected eof")
	}
	b := s.input[s.pos]
	s.pos++
	return b, nil
}

func (s *rivenState) last(offset int) (byte, error) {
	if s.dst-offset < 0 {
		return 0, fmt.Errorf("riven pack underflow")
	}
	return s.out[s.dst-offset], nil
}
