package convert

func handleRivenPatternDelta(state *rivenState, cmd byte) error {
	pattern, err := state.readByte()
	if err != nil {
		return err
	}
	v, err := state.last(2)
	if err != nil {
		return err
	}
	if err := state.writeByte(v - byte(pattern>>4)); err != nil {
		return err
	}
	v, err = state.last(2)
	if err != nil {
		return err
	}
	if cmd == 0xe0 {
		return state.writeByte(v + byte(pattern&0x0f))
	}
	return state.writeByte(v - byte(pattern&0x0f))
}
