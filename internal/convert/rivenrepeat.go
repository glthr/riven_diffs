package convert

func handleRivenRepeat(state *rivenState, cmd byte) error {
	switch {
	case cmd >= 0xa4 && cmd <= 0xa7:
		return repeatNDuplets(state, cmd, 3, true)
	case cmd >= 0xa8 && cmd <= 0xab:
		return repeatNDuplets(state, cmd, 4, false)
	case cmd >= 0xac && cmd <= 0xaf:
		return repeatNDuplets(state, cmd, 5, true)
	case cmd >= 0xb4 && cmd <= 0xb7:
		return repeatNDuplets(state, cmd, 6, false)
	case cmd >= 0xb8 && cmd <= 0xbb:
		return repeatNDuplets(state, cmd, 7, true)
	case cmd >= 0xbc && cmd <= 0xbf:
		return repeatNDuplets(state, cmd, 8, false)
	case cmd >= 0xe4 && cmd <= 0xe7:
		return repeatNDuplets(state, cmd, 9, true)
	case cmd >= 0xe8 && cmd <= 0xeb:
		return repeatNDuplets(state, cmd, 10, false)
	case cmd >= 0xec && cmd <= 0xef:
		return repeatNDuplets(state, cmd, 11, true)
	case cmd >= 0xf4 && cmd <= 0xf7:
		return repeatNDuplets(state, cmd, 12, false)
	case cmd >= 0xf8 && cmd <= 0xfb:
		return repeatNDuplets(state, cmd, 13, true)
	default:
		return nil
	}
}

func repeatNDuplets(state *rivenState, cmd byte, count int, appendByte bool) error {
	m1, err := readRepeatOffset(state, cmd)
	if err != nil {
		return err
	}
	for j := 0; j < count; j++ {
		v, err := state.last(m1)
		if err != nil {
			return err
		}
		if err := state.writeByte(v); err != nil {
			return err
		}
	}
	if appendByte {
		p, err := state.readByte()
		if err != nil {
			return err
		}
		return state.writeByte(p)
	}
	return nil
}

func readRepeatOffset(state *rivenState, cmd byte) (int, error) {
	b, err := state.readByte()
	if err != nil {
		return 0, err
	}
	return (int(cmd&0x03) << 8) + int(b), nil
}
