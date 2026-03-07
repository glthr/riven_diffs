package convert

import "fmt"

func unpackRiven(input []byte, bytesPerRow int, height int) ([]byte, error) {
	if len(input) < 4 {
		return nil, fmt.Errorf("riven pack data too short")
	}
	pos := 4
	out := make([]byte, bytesPerRow*height)
	dst := 0

	for pos < len(input) && dst < len(out) {
		cmd := input[pos]
		pos++
		switch {
		case cmd == 0x00:
			return out, nil
		case cmd >= 0x01 && cmd <= 0x3f:
			for i := 0; i < int(cmd); i++ {
				if pos+1 >= len(input) || dst+1 >= len(out) {
					return out, nil
				}
				out[dst] = input[pos]
				out[dst+1] = input[pos+1]
				dst += 2
				pos += 2
			}
		case cmd >= 0x40 && cmd <= 0x7f:
			if dst < 2 {
				return nil, fmt.Errorf("riven pack underflow")
			}
			p1, p2 := out[dst-2], out[dst-1]
			for i := 0; i < int(cmd-0x40) && dst+1 < len(out); i++ {
				out[dst], out[dst+1] = p1, p2
				dst += 2
			}
		case cmd >= 0x80 && cmd <= 0xbf:
			if dst < 4 {
				return nil, fmt.Errorf("riven pack underflow")
			}
			p1, p2, p3, p4 := out[dst-4], out[dst-3], out[dst-2], out[dst-1]
			for i := 0; i < int(cmd-0x80) && dst+3 < len(out); i++ {
				out[dst], out[dst+1], out[dst+2], out[dst+3] = p1, p2, p3, p4
				dst += 4
			}
		default:
			count := int(cmd - 0xc0)
			for i := 0; i < count; i++ {
				if pos >= len(input) {
					return out, nil
				}
				sub := input[pos]
				pos++
				var err error
				dst, pos, err = handleRivenSubcommand(sub, input, pos, out, dst)
				if err != nil {
					return nil, err
				}
			}
		}
	}

	return out, nil
}
