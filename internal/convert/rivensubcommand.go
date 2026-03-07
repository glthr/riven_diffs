package convert

import "fmt"

func handleRivenSubcommand(cmd byte, input []byte, pos int, out []byte, dst int) (int, int, error) {
	state := &rivenState{input: input, pos: pos, out: out, dst: dst}
	if err := dispatchRivenSubcommand(state, cmd); err != nil {
		return state.dst, state.pos, err
	}
	return state.dst, state.pos, nil
}

func dispatchRivenSubcommand(state *rivenState, cmd byte) error {
	switch {
	case cmd >= 0x01 && cmd <= 0x3f:
		return handleRivenArithmetic(state, cmd)
	case cmd >= 0x40 && cmd <= 0x7f:
		return handleRivenMix(state, cmd)
	case cmd >= 0x80 && cmd <= 0x9f:
		return handleRivenDuplet(state, cmd)
	case cmd == 0xa0 || cmd == 0xb0:
		return handleRivenPattern(state, cmd)
	case cmd >= 0xc0 && cmd <= 0xdf:
		return handleRivenDelta(state, cmd)
	case cmd == 0xe0 || cmd == 0xf0 || cmd == 0xff:
		return handleRivenPatternDelta(state, cmd)
	case cmd >= 0xa4 && cmd <= 0xbf:
		return handleRivenRepeat(state, cmd)
	case cmd >= 0xe4 && cmd <= 0xfb:
		return handleRivenRepeat(state, cmd)
	case cmd == 0xfc:
		return handleRivenSpecialRepeat(state)
	default:
		return fmt.Errorf("unknown riven pack subcommand 0x%02x", cmd)
	}
}
