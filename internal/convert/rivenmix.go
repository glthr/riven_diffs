package convert

type mixHandler struct {
	min     byte
	max     byte
	handler func(*rivenState, byte) error
}

var mixHandlers = []mixHandler{
	{min: 0x40, max: 0x40, handler: handleMixLiteralCommand},
	{min: 0x41, max: 0x4f, handler: handleMixLastCommand},
	{min: 0x50, max: 0x50, handler: handleMixPairCommand},
	{min: 0x51, max: 0x57, handler: handleMixLastThenLiteralCommand},
	{min: 0x59, max: 0x5f, handler: handleMixLiteralThenLastCommand},
	{min: 0x60, max: 0x6f, handler: handleMixLiteralWithOffsetCommand},
	{min: 0x70, max: 0x7f, handler: handleMixLiteralWithNegativeOffsetCommand},
}

func handleRivenMix(state *rivenState, cmd byte) error {
	for _, handler := range mixHandlers {
		if cmd >= handler.min && cmd <= handler.max {
			return handler.handler(state, cmd)
		}
	}
	return nil
}

func handleMixLiteralCommand(state *rivenState, cmd byte) error {
	return handleMixLiteral(state)
}

func handleMixLastCommand(state *rivenState, cmd byte) error {
	return handleMixLast(state, int(cmd&0x0f))
}

func handleMixPairCommand(state *rivenState, cmd byte) error {
	return handleMixPair(state)
}

func handleMixLastThenLiteralCommand(state *rivenState, cmd byte) error {
	return handleMixLastThenLiteral(state, int(cmd&0x07))
}

func handleMixLiteralThenLastCommand(state *rivenState, cmd byte) error {
	return handleMixLiteralThenLast(state, int(cmd&0x07))
}

func handleMixLiteralWithOffsetCommand(state *rivenState, cmd byte) error {
	return handleMixLiteralWithOffset(state, int(cmd&0x0f))
}

func handleMixLiteralWithNegativeOffsetCommand(state *rivenState, cmd byte) error {
	return handleMixLiteralWithNegativeOffset(state, int(cmd&0x0f))
}

func handleMixLiteral(state *rivenState) error {
	p, err := state.readByte()
	if err != nil {
		return err
	}
	if err := state.writeByte(p); err != nil {
		return err
	}
	return writeLast(state, 2)
}

func handleMixLast(state *rivenState, idx int) error {
	v, err := state.last(idx)
	if err != nil {
		return err
	}
	if err := state.writeByte(v); err != nil {
		return err
	}
	return writeLast(state, 2)
}

func handleMixPair(state *rivenState) error {
	p1, err := state.readByte()
	if err != nil {
		return err
	}
	p2, err := state.readByte()
	if err != nil {
		return err
	}
	if err := state.writeByte(p1); err != nil {
		return err
	}
	return state.writeByte(p2)
}

func handleMixLastThenLiteral(state *rivenState, idx int) error {
	v, err := state.last(idx)
	if err != nil {
		return err
	}
	if err := state.writeByte(v); err != nil {
		return err
	}
	p, err := state.readByte()
	if err != nil {
		return err
	}
	return state.writeByte(p)
}

func handleMixLiteralThenLast(state *rivenState, idx int) error {
	p, err := state.readByte()
	if err != nil {
		return err
	}
	if err := state.writeByte(p); err != nil {
		return err
	}
	v, err := state.last(idx)
	if err != nil {
		return err
	}
	return state.writeByte(v)
}

func handleMixLiteralWithOffset(state *rivenState, offset int) error {
	p, err := state.readByte()
	if err != nil {
		return err
	}
	if err := state.writeByte(p); err != nil {
		return err
	}
	v, err := state.last(2)
	if err != nil {
		return err
	}
	return state.writeByte(v + byte(offset))
}

func handleMixLiteralWithNegativeOffset(state *rivenState, offset int) error {
	p, err := state.readByte()
	if err != nil {
		return err
	}
	if err := state.writeByte(p); err != nil {
		return err
	}
	v, err := state.last(2)
	if err != nil {
		return err
	}
	return state.writeByte(v - byte(offset))
}
