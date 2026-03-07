// Package patterns provides shared compiled regex patterns for XML parsing.
package patterns

import "regexp"

// Card XML element patterns
var (
	Name        = regexp.MustCompile(`<name>([^<]+)</name>`)
	SourceStack = regexp.MustCompile(`<sourceStack>([^<]+)</sourceStack>`)
	ID          = regexp.MustCompile(`<id>(\d+)</id>`)
	CardCode    = regexp.MustCompile(`<cardCode>(\d+)</cardCode>`)
	Size        = regexp.MustCompile(`<size>(\d+)</size>`)
	NameRecord  = regexp.MustCompile(`<nameRecord>(-?\d+)</nameRecord>`)
	ZipModePlace = regexp.MustCompile(`<zipModePlace>(\d+)</zipModePlace>`)
	ScriptSize  = regexp.MustCompile(`<scriptSize>(\d+)</scriptSize>`)
	BlstID      = regexp.MustCompile(`<blstId>(\d+)</blstId>`)
	Type        = regexp.MustCompile(`<type>([^<]+)</type>`)
	HexDump     = regexp.MustCompile(`<hexDump>([^<]+)</hexDump>`)
	Index       = regexp.MustCompile(`<index>(\d+)</index>`)
	TBmpID      = regexp.MustCompile(`tBmpId="(\d+)"`)
	MouseCursor = regexp.MustCompile(`<mouseCursor>(\d+)</mouseCursor>`)
)

// Rectangle coordinate patterns
var (
	Left   = regexp.MustCompile(`<left>(-?\d+)</left>`)
	Top    = regexp.MustCompile(`<top>(-?\d+)</top>`)
	Right  = regexp.MustCompile(`<right>(-?\d+)</right>`)
	Bottom = regexp.MustCompile(`<bottom>(-?\d+)</bottom>`)
)

// Multi-line patterns (use (?s) for DOTALL mode)
var (
	Hotspot      = regexp.MustCompile(`(?s)<hotspot id="(\d+)">(.*?)</hotspot>`)
	Script       = regexp.MustCompile(`(?s)<script>\s*(.*?)\s*</script>`)
	PictureList  = regexp.MustCompile(`(?s)<pictureList[^>]*>(.*?)</pictureList>`)
	Record       = regexp.MustCompile(`(?s)<record id="(\d+)">(.*?)</record>`)
	Image        = regexp.MustCompile(`<image name="([^"]+)"[^>]*>`)
	Rectangle    = regexp.MustCompile(`(?s)<rectangle>(.*?)</rectangle>`)
	MainScript   = regexp.MustCompile(`(?s)<mainScript>(.*?)</mainScript>`)
	ParsedScript = regexp.MustCompile(`(?s)<parsedScript>(.*?)</parsedScript>`)
	Handler      = regexp.MustCompile(`(?s)<handler id="(\d+)" eventType="(\d+)" eventName="([^"]+)">(.*?)</handler>`)
	Command      = regexp.MustCompile(`(?s)<command id="(\d+)" cmd="(\d+)" argCount="(\d+)">(.*?)</command>`)
	HandlerCount = regexp.MustCompile(`<handlerCount>(\d+)</handlerCount>`)
	CommandCount = regexp.MustCompile(`<commandCount>(\d+)</commandCount>`)
)
