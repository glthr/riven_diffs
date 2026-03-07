package convert

func handleRivenDuplet(state *rivenState, cmd byte) error {
	m := int(cmd & 0x0f)
	switch {
	case cmd >= 0x80 && cmd <= 0x8f:
		v, err := state.last(2)
		if err != nil {
			return err
		}
		if err := state.writeByte(v + byte(m)); err != nil {
			return err
		}
		return writeLast(state, 2)
	case cmd >= 0x90 && cmd <= 0x9f:
		v, err := state.last(2)
		if err != nil {
			return err
		}
		if err := state.writeByte(v + byte(m)); err != nil {
			return err
		}
		p, err := state.readByte()
		if err != nil {
			return err
		}
		return state.writeByte(p)
	default:
		return nil
	}
}
