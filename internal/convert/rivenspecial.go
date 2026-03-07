package convert

func handleRivenSpecialRepeat(state *rivenState) error {
	b1, err := state.readByte()
	if err != nil {
		return err
	}
	b2, err := state.readByte()
	if err != nil {
		return err
	}
	m1 := (int(b1&0x03) << 8) + int(b2)
	iterations := int((b1 >> 3) + 1)

	for j := 0; j < iterations; j++ {
		if err := writeRepeatPair(state, m1); err != nil {
			return err
		}
	}
	if err := writeRepeatSingle(state, m1); err != nil {
		return err
	}
	if (b1 & (1 << 2)) == 0 {
		p, err := state.readByte()
		if err != nil {
			return err
		}
		return state.writeByte(p)
	}
	return writeRepeatSingle(state, m1)
}

func writeRepeatPair(state *rivenState, offset int) error {
	if err := writeRepeatSingle(state, offset); err != nil {
		return err
	}
	return writeRepeatSingle(state, offset)
}

func writeRepeatSingle(state *rivenState, offset int) error {
	v, err := state.last(offset)
	if err != nil {
		return err
	}
	return state.writeByte(v)
}
