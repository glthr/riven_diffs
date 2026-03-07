package constants

// GlobalCardMapping represents a comprehensive mapping of all cards across all stacks.
// RMAP stores 32-bit card codes; the record index corresponds to the CARD resource ID.
type GlobalCardMapping struct {
	StackName string
	CardID    uint16
	CardCode  uint32 // From RMAP resource
	CardName  string // From NAME resource #1
}
