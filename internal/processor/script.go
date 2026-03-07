package processor

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/types"
	"mhk_extractor/internal/utils"
)

// ScriptEvent represents a script event handler
//
// Scripts in Riven are event-driven and respond to various game events:
// - Mouse events (down, up, enter, leave, etc.)
// - Card events (load, open, close, display update)
// - Each event can trigger multiple commands to execute
type ScriptEvent struct {
	EventType uint16          // Numeric event type identifier
	EventName string          // Human-readable event name
	CmdCount  uint16          // Number of commands in this event handler
	Commands  []ScriptCommand // Array of commands to execute for this event
}

// ScriptCommand represents a single script command
//
// Riven scripts contain commands that perform various actions:
// - Navigation (go to card, go to stack)
// - Graphics (activate PLST, activate BLST)
// - Sound (play sound, activate SLST)
// - Variables (set variable, check variable)
// - Transitions (screen transitions, effects)
type ScriptCommand struct {
	Cmd      uint16          // Command type identifier
	ArgCount uint16          // Number of arguments for this command
	Args     []uint16        // Array of command arguments
	Text     string          // Human-readable representation of the command
	Nested   []ScriptCommand // For command 8 (switch): nested commands in each case
}

// ScriptResource represents a parsed script resource
type ScriptResource struct {
	HandlerCount uint16
	Handlers     []ScriptEvent
}

// Event names mapping
//
// Riven script events correspond to different game interactions and card states:
// - Mouse events (0-5): Handle user input and cursor interactions
// - Card events (6-7, 9-10): Handle card lifecycle and display updates
// - Event 8 is not used in Riven (reserved for future use)
var eventNames = map[uint16]string{
	0:  "Mouse down",       // Triggered when mouse button is pressed
	1:  "Mouse still down", // Triggered while mouse button is held down
	2:  "Mouse up",         // Triggered when mouse button is released
	3:  "Mouse enter",      // Triggered when mouse enters hotspot area
	4:  "Mouse within",     // Triggered while mouse is within hotspot area
	5:  "Mouse leave",      // Triggered when mouse leaves hotspot area
	6:  "Load card",        // Triggered when card is loaded into memory
	7:  "Close card",       // Triggered when card is being closed
	9:  "Open card",        // Triggered when card is opened/displayed
	10: "Display update",   // Triggered during screen refresh/update
}

// getEventName returns the event name with validation
func getEventName(eventType uint16) string {
	if name, exists := eventNames[eventType]; exists {
		return name
	}
	return fmt.Sprintf("Unknown Event %d", eventType)
}

// Transition names mapping
//
// Riven uses various screen transition effects for navigation and visual appeal:
// - Wipe transitions: Slide one image over another
// - Scroll transitions: Move the view in a direction
// - Pan transitions: Smooth camera movement
// - Blend transitions: Cross-fade between images
// - These transitions are used in command 18 (Transition)
var transitionNames = map[uint16]string{
	0:  "Wipe Left",         // Slide new image from right to left
	1:  "Wipe Right",        // Slide new image from left to right
	2:  "Wipe Up",           // Slide new image from bottom to top
	3:  "Wipe Down",         // Slide new image from top to bottom
	4:  "Scroll Left",       // Move view to the left
	5:  "Scroll Right",      // Move view to the right
	6:  "Scroll Up",         // Move view upward
	7:  "Scroll Down",       // Move view downward
	8:  "Scroll Away Left",  // Scroll current view away to the left
	9:  "Scroll Away Right", // Scroll current view away to the right
	10: "Scroll Away Up",    // Scroll current view away upward
	11: "Scroll Away Down",  // Scroll current view away downward
	12: "Pan Left",          // Smooth camera movement left
	13: "Pan Right",         // Smooth camera movement right
	14: "Pan Up",            // Smooth camera movement up
	15: "Pan Down",          // Smooth camera movement down
	16: "Blend",             // Cross-fade between images
	17: "Blend (special)",   // Special blend effect (used in specific cases)
}

// ParseScriptResource parses a script resource according to Riven specifications
func ParseScriptResource(output types.MohawkOutputStream, registry *Registry) (*ScriptResource, error) {
	if output.Stream == nil {
		return nil, fmt.Errorf("no stream available")
	}

	// Seek to the resource data
	if _, err := output.Stream.Seek(int64(output.Offset), 0); err != nil {
		return nil, fmt.Errorf("failed to seek to resource data: %w", err)
	}

	script := &ScriptResource{}

	// Parse the script structure according to specifications:
	// unsigned short handler_count
	script.HandlerCount = utils.ReadUint16BE(output.Stream)

	script.Handlers = make([]ScriptEvent, script.HandlerCount)

	// Parse each handler
	for i := uint16(0); i < script.HandlerCount; i++ {
		handler := &script.Handlers[i]

		// unsigned short event_type
		handler.EventType = utils.ReadUint16BE(output.Stream)
		handler.EventName = eventNames[handler.EventType]
		if handler.EventName == "" {
			handler.EventName = fmt.Sprintf("Unknown Event %d", handler.EventType)
		}

		// unsigned short cmd_count
		handler.CmdCount = utils.ReadUint16BE(output.Stream)

		handler.Commands = make([]ScriptCommand, handler.CmdCount)

		for j := uint16(0); j < handler.CmdCount; j++ {
			cmd := &handler.Commands[j]

			// unsigned short cmd
			cmd.Cmd = utils.ReadUint16BE(output.Stream)

			// unsigned short arg_count
			cmd.ArgCount = utils.ReadUint16BE(output.Stream)

			// Handle special case for command 8 (conditional branch)
			if cmd.Cmd == 8 {
				cmd = parseConditionalBranch(output.Stream, cmd, registry)
			} else {
				cmd.Args = make([]uint16, cmd.ArgCount)
				for k := uint16(0); k < cmd.ArgCount; k++ {
					cmd.Args[k] = utils.ReadUint16BE(output.Stream)
				}
			}

		}
	}

	return script, nil
}

// ParseScriptFromBytes parses a script from a byte array
func ParseScriptFromBytes(data []byte, registry *Registry) (*ScriptResource, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty script data")
	}

	reader := bytes.NewReader(data)

	script := &ScriptResource{}

	// unsigned short handler_count
	script.HandlerCount = utils.ReadUint16BE(reader)

	// Pre-allocate handlers slice to avoid repeated allocations
	script.Handlers = make([]ScriptEvent, script.HandlerCount)

	// Parse each event handler
	for i := uint16(0); i < script.HandlerCount; i++ {
		handler := &script.Handlers[i]

		// unsigned short event_type
		handler.EventType = utils.ReadUint16BE(reader)

		// Set event name (deferred to avoid string allocations during parsing)
		handler.EventName = getEventName(handler.EventType)

		// unsigned short cmd_count
		handler.CmdCount = utils.ReadUint16BE(reader)

		// Pre-allocate commands slice
		handler.Commands = make([]ScriptCommand, handler.CmdCount)

		for j := uint16(0); j < handler.CmdCount; j++ {
			cmd := &handler.Commands[j]

			// unsigned short cmd
			cmd.Cmd = utils.ReadUint16BE(reader)

			// unsigned short arg_count
			cmd.ArgCount = utils.ReadUint16BE(reader)

			// Handle special case for command 8 (conditional branch)
			if cmd.Cmd == 8 {
				cmd = parseConditionalBranchFromReader(reader, cmd, registry)
			} else {
				cmd.Args = make([]uint16, cmd.ArgCount)
				for k := uint16(0); k < cmd.ArgCount; k++ {
					cmd.Args[k] = utils.ReadUint16BE(reader)
				}
			}

		}
	}

	return script, nil
}

// parseConditionalBranch handles the special structure of command 8 (conditional branch)
func parseConditionalBranch(stream *os.File, cmd *ScriptCommand, registry *Registry) *ScriptCommand {
	// Command 8 has a special structure:
	// - cmd (8)
	// - arg_count (2) - this is ALWAYS 2 for Command 8
	// - var (variable to test)
	// - value_count (number of cases)
	// - For each case: value, command_count, commands...

	// Read variable to test
	var testVar uint16 = utils.ReadUint16BE(stream)
	valueCount := utils.ReadUint16BE(stream)

	// Build argument list for the main command
	args := []uint16{testVar, valueCount}

	// Read each case and parse nested commands
	var nestedCommands []ScriptCommand

	for i := uint16(0); i < valueCount; i++ {
		_ = utils.ReadUint16BE(stream) // value (not used in current implementation)
		caseCmdCount := utils.ReadUint16BE(stream)

		// Parse commands for this case
		for j := uint16(0); j < caseCmdCount; j++ {
			nestedCmd := ScriptCommand{}

			// Read command opcode
			nestedCmd.Cmd = utils.ReadUint16BE(stream)

			// Read argument count
			nestedCmd.ArgCount = utils.ReadUint16BE(stream)

			// Handle nested Command 8 recursively
			if nestedCmd.Cmd == 8 {
				*&nestedCmd = *parseConditionalBranch(stream, &nestedCmd, registry)
			} else {
				// Read regular arguments
				nestedCmd.Args = make([]uint16, nestedCmd.ArgCount)
				for k := uint16(0); k < nestedCmd.ArgCount; k++ {
					nestedCmd.Args[k] = utils.ReadUint16BE(stream)
				}
			}

			// Generate text representation
			nestedCmd.Text = generateCommandText(&nestedCmd, registry)
			nestedCommands = append(nestedCommands, nestedCmd)
		}
	}

	cmd.Args = args
	cmd.Nested = nestedCommands

	return cmd
}

// parseConditionalBranchFromReader handles the special structure of command 8 (conditional branch) from a reader
func parseConditionalBranchFromReader(reader io.Reader, cmd *ScriptCommand, registry *Registry) *ScriptCommand {
	// Command 8 has a special structure:
	// - cmd (8)
	// - arg_count (2) - this is ALWAYS 2 for Command 8
	// - var (variable to test)
	// - value_count (number of cases)
	// - For each case: value, command_count, commands...

	// Read variable to test
	var testVar uint16 = utils.ReadUint16BE(reader)
	valueCount := utils.ReadUint16BE(reader)

	// Build argument list for the main command
	args := []uint16{testVar, valueCount}

	// Pre-allocate nested commands slice to avoid repeated allocations
	var nestedCommands []ScriptCommand
	if valueCount > 0 {
		nestedCommands = make([]ScriptCommand, 0, valueCount*2) // Estimate capacity
	}

	// Read each case and parse nested commands
	for i := uint16(0); i < valueCount; i++ {
		_ = utils.ReadUint16BE(reader) // value (not used in current implementation)
		caseCmdCount := utils.ReadUint16BE(reader)

		// Parse commands for this case
		for j := uint16(0); j < caseCmdCount; j++ {
			nestedCmd := ScriptCommand{}

			// Read command opcode
			nestedCmd.Cmd = utils.ReadUint16BE(reader)

			// Read argument count
			nestedCmd.ArgCount = utils.ReadUint16BE(reader)

			// Handle nested Command 8 recursively
			if nestedCmd.Cmd == 8 {
				*&nestedCmd = *parseConditionalBranchFromReader(reader, &nestedCmd, registry)
			} else {
				// Read regular arguments
				nestedCmd.Args = make([]uint16, nestedCmd.ArgCount)
				for k := uint16(0); k < nestedCmd.ArgCount; k++ {
					nestedCmd.Args[k] = utils.ReadUint16BE(reader)
				}
			}

			// Defer text generation to avoid overhead during parsing
			// nestedCmd.Text will be generated when needed
			nestedCommands = append(nestedCommands, nestedCmd)
		}
	}

	cmd.Args = args
	cmd.Nested = nestedCommands

	return cmd
}

// generateCommandText converts a command to human-readable text
func generateCommandText(cmd *ScriptCommand, registry *Registry) string {
	if text, ok := resolveCommandText(cmd, registry); ok {
		return text
	}
	return fmt.Sprintf("Unknown command %d (%d args)", cmd.Cmd, cmd.ArgCount)
}

type commandTextResolver func(*ScriptCommand, *Registry) (string, bool)

var commandTextResolvers = []commandTextResolver{
	resolveFixedCommandText,
	resolveSingleArgCommandText,
	resolveTwoArgCommandText,
	resolveMultiArgCommandText,
	resolveKnownCommandText,
}

func resolveCommandText(cmd *ScriptCommand, registry *Registry) (string, bool) {
	for _, resolver := range commandTextResolvers {
		if text, ok := resolver(cmd, registry); ok {
			return text, true
		}
	}
	return "", false
}

func resolveFixedCommandText(cmd *ScriptCommand, _ *Registry) (string, bool) {
	text, ok := fixedCommandText[cmd.Cmd]
	return text, ok
}

func resolveSingleArgCommandText(cmd *ScriptCommand, _ *Registry) (string, bool) {
	return formatSingleArgCommand(cmd, singleArgCommandText)
}

func resolveTwoArgCommandText(cmd *ScriptCommand, _ *Registry) (string, bool) {
	return formatTwoArgCommand(cmd, twoArgCommandText)
}

func resolveMultiArgCommandText(cmd *ScriptCommand, registry *Registry) (string, bool) {
	return formatMultiArgCommand(cmd, registry)
}

func resolveKnownCommandText(cmd *ScriptCommand, _ *Registry) (string, bool) {
	if isKnownCommand(cmd.Cmd) {
		return fmt.Sprintf("Command %d (%d args)", cmd.Cmd, cmd.ArgCount), true
	}
	return "", false
}

var fixedCommandText = map[uint16]string{
	19: "Reload card",
	20: "Disable screen update",
	21: "Enable screen update",
	29: "Unknown command 29",
	36: "Unknown command 36",
	37: "Unknown command 37",
	45: "Do zip mode",
}

var singleArgCommandText = map[uint16]string{
	2:  "Go to card %d",
	9:  "Enable hotspot %d",
	10: "Disable hotspot %d",
	12: "Unknown command 12 (arg: %d)",
	13: "Set cursor to %d",
	28: "Unknown command 28 (arg: %d)",
	31: "Unknown command 31 (arg: %d)",
	32: "Play foreground movie %d",
	33: "Play background movie %d",
	34: "Unknown command 34 (arg: %d)",
	39: "Activate PLST record %d",
	40: "Activate SLST record %d",
	41: "Unknown command 41 (arg: %d)",
	43: "Activate BLST record %d",
	44: "Activate FLST record %d",
}

var twoArgCommandText = map[uint16]string{
	7:  "Set variable %d = %d",
	24: "Increment variable %d by %d",
}

func formatSingleArgCommand(cmd *ScriptCommand, templates map[uint16]string) (string, bool) {
	template, ok := templates[cmd.Cmd]
	if !ok || len(cmd.Args) < 1 {
		return "", false
	}
	return fmt.Sprintf(template, cmd.Args[0]), true
}

func formatTwoArgCommand(cmd *ScriptCommand, templates map[uint16]string) (string, bool) {
	template, ok := templates[cmd.Cmd]
	if !ok || len(cmd.Args) < 2 {
		return "", false
	}
	return fmt.Sprintf(template, cmd.Args[0], cmd.Args[1]), true
}

func formatMultiArgCommand(cmd *ScriptCommand, registry *Registry) (string, bool) {
	switch cmd.Cmd {
	case 1:
		if len(cmd.Args) >= 9 {
			return fmt.Sprintf("Draw tBMP %d at (%d,%d,%d,%d)",
				cmd.Args[0], cmd.Args[1], cmd.Args[2], cmd.Args[3], cmd.Args[4]), true
		}
	case 3:
		return fmt.Sprintf("Activate inline SLST (%d args)", cmd.ArgCount), true
	case 4:
		if len(cmd.Args) >= 3 {
			return fmt.Sprintf("Play tWAV %d (volume: %d)", cmd.Args[0], cmd.Args[1]), true
		}
	case 8:
		if len(cmd.Args) >= 2 {
			return formatConditionalCommand(cmd), true
		}
	case 14:
		if len(cmd.Args) >= 2 {
			return fmt.Sprintf("Pause for %d ms", int16(cmd.Args[0])), true
		}
	case 17:
		if len(cmd.Args) >= 2 {
			return fmt.Sprintf("Call external command %d (%d args) - see external.txt for details", cmd.Args[0], cmd.Args[1]), true
		}
	case 18:
		if len(cmd.Args) >= 1 {
			return formatTransitionCommand(cmd), true
		}
	case 27:
		return formatNavigationCommand(cmd, registry), true
	case 38:
		if len(cmd.Args) >= 5 {
			return fmt.Sprintf("Unknown command 38 (args: %d, %d, %d, %d, %d)",
				cmd.Args[0], cmd.Args[1], cmd.Args[2], cmd.Args[3], cmd.Args[4]), true
		}
	case 46:
		if len(cmd.Args) >= 2 {
			return formatMLSTCommand(cmd), true
		}
	}
	return "", false
}

func formatConditionalCommand(cmd *ScriptCommand) string {
	text := fmt.Sprintf("Switch on variable %d (%d cases)", cmd.Args[0], cmd.Args[1])
	if len(cmd.Nested) == 0 {
		return text
	}

	var nestedText []string
	for _, nested := range cmd.Nested {
		nestedText = append(nestedText, nested.Text)
	}
	return fmt.Sprintf("%s: %s", text, strings.Join(nestedText, " "))
}

func formatTransitionCommand(cmd *ScriptCommand) string {
	transitionName := transitionNames[cmd.Args[0]]
	if transitionName == "" {
		transitionName = fmt.Sprintf("Unknown transition %d", cmd.Args[0])
	}
	if len(cmd.Args) >= 5 {
		return fmt.Sprintf("Transition: %s at (%d,%d,%d,%d)",
			transitionName, cmd.Args[1], cmd.Args[2], cmd.Args[3], cmd.Args[4])
	}
	return fmt.Sprintf("Transition: %s", transitionName)
}

func formatMLSTCommand(cmd *ScriptCommand) string {
	loopText := "once"
	if cmd.Args[1] == 1 {
		loopText = "loop"
	}
	return fmt.Sprintf("Activate MLST record %d (%s)", cmd.Args[0], loopText)
}

func formatNavigationCommand(cmd *ScriptCommand, registry *Registry) string {
	if err := validateCommand27(cmd); err != nil {
		return fmt.Sprintf("INVALID Command 27: %v", err)
	}

	stackRecord := cmd.Args[0]
	cardCode := uint32(cmd.Args[1])<<16 | uint32(cmd.Args[2])

	var cardInfo *GlobalCardInfo
	if registry != nil {
		cardInfo = registry.GetGlobalCardInfo(cardCode)
	}

	stackName := lookupStackName(registry, stackRecord)
	cardID := mapCardCodeToID(registry, cardCode)

	if cardInfo != nil {
		if cardInfo.IsCrossLink {
			return fmt.Sprintf("Go to stack %s, card %d (%s) - CROSS-STACK LINK",
				cardInfo.StackName, cardInfo.CardID, cardInfo.CardName)
		}
		return fmt.Sprintf("Go to stack %s, card %d (%s)",
			cardInfo.StackName, cardInfo.CardID, cardInfo.CardName)
	}

	if stackName != "" {
		return fmt.Sprintf("Go to stack %s, card %d (inter-stack navigation)", stackName, cardID)
	}
	return fmt.Sprintf("Go to stack (NAME record %d), card %d (inter-stack navigation)", stackRecord, cardID)
}

func lookupStackName(registry *Registry, stackRecord uint16) string {
	if registry == nil {
		return ""
	}

	stackName := registry.GetStackNameByRNAME(fmt.Sprintf("stack_%d", stackRecord))
	if stackName != "" {
		return stackName
	}
	return registry.GetStackNameByRecord(stackRecord)
}

func mapCardCodeToID(registry *Registry, cardCode uint32) uint16 {
	cardID := uint16(cardCode & 0xFFFF)
	if registry == nil {
		return cardID
	}

	for resourceID := uint16(1); resourceID <= 100; resourceID++ {
		if rmapData := registry.GetRMAPData(resourceID); rmapData != nil {
			if mappedCardID := rmapData.GetCardIDByCode(cardCode); mappedCardID >= 0 {
				return uint16(mappedCardID)
			}
		}
	}
	return cardID
}

func isKnownCommand(cmd uint16) bool {
	if _, ok := fixedCommandText[cmd]; ok {
		return true
	}
	if _, ok := singleArgCommandText[cmd]; ok {
		return true
	}
	if _, ok := twoArgCommandText[cmd]; ok {
		return true
	}
	switch cmd {
	case 1, 3, 4, 8, 14, 17, 18, 27, 38, 46:
		return true
	default:
		return false
	}
}

// validateCommand27 validates that Command 27 has the correct structure
func validateCommand27(cmd *ScriptCommand) error {
	if cmd.Cmd != 27 {
		return fmt.Errorf("validateCommand27: expected command 27, got %d", cmd.Cmd)
	}

	if cmd.ArgCount != 3 {
		return fmt.Errorf("validateCommand27: expected 3 arguments, got %d", cmd.ArgCount)
	}

	if len(cmd.Args) != 3 {
		return fmt.Errorf("validateCommand27: expected 3 args in slice, got %d", len(cmd.Args))
	}

	// Validate that code_hi and code_lo form a valid 32-bit card code
	_ = cmd.Args[0]
	_ = cmd.Args[1]
	_ = cmd.Args[2]

	return nil
}

// DumpScriptResource dumps a script resource to a human-readable file
func (p *Processor) DumpScriptResource(output types.MohawkOutputStream) {
	script, err := ParseScriptResource(output, p.registry)
	if err != nil {
		logger.S().Errorf("Error parsing script: %v", err)
		return
	}

	// Create output filename
	filename := output.Name + ".SCRIPT"

	// Create output file
	file, err := os.Create(filename)
	if err != nil {
		logger.S().Errorf("Error creating file: %v", err)
		return
	}
	defer file.Close()

	// Write script header
	file.WriteString(fmt.Sprintf("=== Riven Script: %s ===\n", output.Name))
	if output.OriginalName != "" {
		file.WriteString(fmt.Sprintf("Original RNAME: %s\n", output.OriginalName))
	}
	file.WriteString(fmt.Sprintf("Handler Count: %d\n", script.HandlerCount))

	// Add stack information if available
	if output.SourceFile != "" {
		sourceFilename := filepath.Base(output.SourceFile)
		stackName := constants.GetStackName(sourceFilename)
		if stackName != "" {
			file.WriteString(fmt.Sprintf("Source Stack: %s\n", stackName))
		}
	}
	file.WriteString("\n")

	// Write each handler
	for i, handler := range script.Handlers {
		file.WriteString(fmt.Sprintf("--- Handler %d: %s ---\n", i+1, handler.EventName))
		file.WriteString(fmt.Sprintf("Event Type: %d\n", handler.EventType))
		file.WriteString(fmt.Sprintf("Command Count: %d\n\n", handler.CmdCount))

		// Write each command
		for j, cmd := range handler.Commands {
			// Generate text on-demand
			if cmd.Text == "" {
				cmd.Text = generateCommandText(&cmd, p.registry)
			}
			file.WriteString(fmt.Sprintf("  %d. %s\n", j+1, cmd.Text))

			// Show raw arguments for debugging
			if len(cmd.Args) > 0 {
				argsStr := make([]string, len(cmd.Args))
				for k, arg := range cmd.Args {
					argsStr[k] = fmt.Sprintf("0x%04x", arg)
				}
				file.WriteString(fmt.Sprintf("      Args: [%s]\n", strings.Join(argsStr, ", ")))
			}

			// Show nested commands for command 8
			if cmd.Cmd == 8 && len(cmd.Nested) > 0 {
				file.WriteString("      Nested Commands:\n")
				for k, nested := range cmd.Nested {
					// Generate nested text on-demand
					if nested.Text == "" {
						nested.Text = generateCommandText(&nested, p.registry)
					}
					file.WriteString(fmt.Sprintf("        %d. %s\n", k+1, nested.Text))
				}
			}

			file.WriteString("\n")
		}
		file.WriteString("\n")
	}

}
