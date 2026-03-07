package convert

func handleRivenArithmetic(state *rivenState, cmd byte) error {
	m := int(cmd & 0x0f)
	switch {
	case cmd >= 0x01 && cmd <= 0x0f:
		return writeLastTwo(state, m*2)
	case cmd == 0x10:
		if err := writeLast(state, 2); err != nil {
			return err
		}
		p, err := state.readByte()
		if err != nil {
			return err
		}
		return state.writeByte(p)
	case cmd >= 0x11 && cmd <= 0x1f:
		if err := writeLast(state, 2); err != nil {
			return err
		}
		v, err := state.last(m)
		if err != nil {
			return err
		}
		return state.writeByte(v)
	case cmd >= 0x20 && cmd <= 0x2f:
		if err := writeLast(state, 2); err != nil {
			return err
		}
		v, err := state.last(2)
		if err != nil {
			return err
		}
		return state.writeByte(v + byte(m))
	case cmd >= 0x30 && cmd <= 0x3f:
		if err := writeLast(state, 2); err != nil {
			return err
		}
		v, err := state.last(2)
		if err != nil {
			return err
		}
		return state.writeByte(v - byte(m))
	default:
		return nil
	}
}

func writeLast(state *rivenState, offset int) error {
	v, err := state.last(offset)
	if err != nil {
		return err
	}
	return state.writeByte(v)
}

func writeLastTwo(state *rivenState, offset int) error {
	if err := writeLast(state, offset); err != nil {
		return err
	}
	return writeLast(state, offset)
}
