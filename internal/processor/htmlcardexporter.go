package processor

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html/template"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/disintegration/imaging"

	"mhk_extractor/internal/constants"
	"mhk_extractor/internal/imagediff"
	"mhk_extractor/internal/logger"
	"mhk_extractor/internal/patterns"
	"mhk_extractor/internal/utils"
)

// Pattern aliases for backward compatibility with existing code
var (
	namePattern         = patterns.Name
	sourceStackPattern  = patterns.SourceStack
	idPattern           = patterns.ID
	cardCodePattern     = patterns.CardCode
	sizePattern         = patterns.Size
	nameRecordPattern   = patterns.NameRecord
	zipModePlacePattern = patterns.ZipModePlace
	scriptSizePattern   = patterns.ScriptSize
	hotspotPattern      = patterns.Hotspot
	blstIdPattern       = patterns.BlstID
	typePattern         = patterns.Type
	hexDumpPattern      = patterns.HexDump
	scriptPattern       = patterns.Script
	pictureListPattern  = patterns.PictureList
	recordPattern       = patterns.Record
	imagePattern        = patterns.Image
	indexPattern        = patterns.Index
	tBmpPattern         = patterns.TBmpID
	rectanglePattern    = patterns.Rectangle
	leftPattern         = patterns.Left
	topPattern          = patterns.Top
	rightPattern        = patterns.Right
	bottomPattern       = patterns.Bottom
	mainScriptPattern   = patterns.MainScript
	parsedScriptPattern = patterns.ParsedScript
	handlerCountPattern = patterns.HandlerCount
	handlerPattern      = patterns.Handler
	commandCountPattern = patterns.CommandCount
	commandPattern      = patterns.Command
	mouseCursorPattern  = patterns.MouseCursor
	hotspotIndexPattern = patterns.Index
)

func (e *HTMLExporter) SetHTMLOutputRoot(root string) {
	e.htmlOutputRoot = filepath.Clean(root)
}

func (e *HTMLExporter) SetCardsOutputRoot(root string) {
	e.cardsOutputRoot = filepath.Clean(root)
}

const (
	MaxImageWidth  = 2048
	MaxImageHeight = 2048

	JPEGQuality = 85

	EnableImageCompression = true

	EnableParallelProcessing = true

	ImageBatchSize = 10

	EnableDebugLogging = true
	DebugLogInterval   = 100 // Log every N processed images
)

func (e *HTMLExporter) ResetCardCollection() {
	e.cardsLock.Lock()
	defer e.cardsLock.Unlock()
	e.allCards = []NavigationItem{}
}

func (e *HTMLExporter) ClearCaches() {
	e.imagePathCacheMutex.Lock()
	e.imagePathCache = make(map[string]string)
	e.imagePathCacheInitialized = false
	e.imagePathCacheMutex.Unlock()
}

func (e *HTMLExporter) PreInitializeImageCache() error {
	return e.initializeImagePathCache()
}

func (e *HTMLExporter) initializeImagePathCache() error {
	e.imagePathCacheMutex.Lock()
	defer e.imagePathCacheMutex.Unlock()

	if e.imagePathCacheInitialized {
		return nil
	}

	currentDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("could not get current directory: %v", err)
	}

	projectRoot := currentDir
	for {
		outputPath := filepath.Join(projectRoot, "output", "images")
		if _, err := os.Stat(outputPath); err == nil {
			break
		}
		parent := filepath.Dir(projectRoot)
		if parent == projectRoot {
			break
		}
		projectRoot = parent
	}

	referenceCandidates := []string{
		filepath.Join(projectRoot, "output", "images"),
	}
	referenceDir := ""
	for _, candidate := range referenceCandidates {
		if _, err := os.Stat(candidate); err == nil {
			referenceDir = candidate
			break
		}
	}

	// If no reference directory exists, keep cache empty and continue quietly.
	if referenceDir == "" {
		e.imagePathCacheInitialized = true
		return nil
	}

	// Build complete cache by scanning all PNG files
	err = e.buildImagePathCache(referenceDir)
	if err != nil {
		return fmt.Errorf("error building image path cache: %v", err)
	}

	e.imagePathCacheInitialized = true
	return nil
}

// buildImagePathCache recursively scans directory and builds cache of image names to file paths
func (e *HTMLExporter) buildImagePathCache(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())

		if entry.IsDir() {
			// Recursively scan subdirectories
			if err := e.buildImagePathCache(path); err != nil {
				return err
			}
		} else if strings.HasSuffix(entry.Name(), ".png") {
			// Found a PNG file, add to cache
			e.imagePathCache[entry.Name()] = path
		}
	}

	return nil
}

// AddCardToCollection adds a card to the navigation collection.
func (e *HTMLExporter) AddCardToCollection(stackName string, cardID uint32, cardName string, fileName string, directory string) {
	// Get card code from global registry or generate mock code
	cardCode := e.registry.GetCardCodeByStackAndID(stackName, uint16(cardID))

	// Check if this card contains "go to stack" commands
	hasGoToStack := hasGoToStackCommand(stackName, cardID)

	e.cardsLock.Lock()
	e.allCards = append(e.allCards, NavigationItem{
		StackName:    stackName,
		CardID:       cardID,
		CardName:     cardName,
		CardCode:     cardCode,
		FileName:     fileName,
		Directory:    directory,
		IsCurrent:    false,
		Color:        getStackColor(stackName),
		HasGoToStack: hasGoToStack,
		ImageCount:   0, // Will be populated later
		HotspotCount: 0, // Will be populated later
		ScriptSize:   0, // Will be populated later
	})
	e.cardsLock.Unlock()
}

// UpdateCardMetrics updates the metrics for a card in the collection.
func (e *HTMLExporter) UpdateCardMetrics(stackName string, cardID uint32, imageCount int, hotspotCount int, scriptSize int) {
	e.cardsLock.Lock()
	defer e.cardsLock.Unlock()
	for i, card := range e.allCards {
		if card.StackName == stackName && card.CardID == cardID {
			e.allCards[i].ImageCount = imageCount
			e.allCards[i].HotspotCount = hotspotCount
			e.allCards[i].ScriptSize = scriptSize

			// Calculate diff range if there are multiple images
			if imageCount >= 2 {
				diffMin, diffMax, hasComparisons := calculateDiffRange(stackName, cardID, imageCount)
				e.allCards[i].DiffMin = diffMin
				e.allCards[i].DiffMax = diffMax
				e.allCards[i].HasComparisons = hasComparisons
			} else {
				e.allCards[i].DiffMin = 0
				e.allCards[i].DiffMax = 0
				e.allCards[i].HasComparisons = false
			}
			break
		}
	}
}

// UpdateCardMetricsWithImages updates metrics using actual image data for diff calculation.
func (e *HTMLExporter) UpdateCardMetricsWithImages(stackName string, cardID uint32, imageCount int, hotspotCount int, scriptSize int, images []EmbeddedImage) {
	e.cardsLock.Lock()
	defer e.cardsLock.Unlock()
	for i, card := range e.allCards {
		if card.StackName == stackName && card.CardID == cardID {
			e.allCards[i].ImageCount = imageCount
			e.allCards[i].HotspotCount = hotspotCount
			e.allCards[i].ScriptSize = scriptSize

			// Calculate diff range using actual image data
			if len(images) >= 2 {
				diffMin, diffMax, hasComparisons := calculateDiffRangeFromImages(images)
				e.allCards[i].DiffMin = diffMin
				e.allCards[i].DiffMax = diffMax
				e.allCards[i].HasComparisons = hasComparisons
			} else {
				e.allCards[i].DiffMin = 0
				e.allCards[i].DiffMax = 0
				e.allCards[i].HasComparisons = false
			}
			break
		}
	}
}

// calculateDiffRange calculates the minimum and maximum diff percentages for a card
func calculateDiffRange(stackName string, cardID uint32, imageCount int) (float64, float64, bool) {
	// If there are less than 2 images, no comparison is possible
	if imageCount < 2 {
		return 0, 0, false
	}

	// Get the actual images for this card to calculate real diff percentages
	images := getCardImagesForDiffCalculation(stackName, cardID)
	if len(images) < 2 {
		return 0, 0, false
	}

	// Group images by dimensions
	imageGroups := make(map[string][]EmbeddedImage)
	for _, img := range images {
		key := fmt.Sprintf("%dx%d", img.Width, img.Height)
		imageGroups[key] = append(imageGroups[key], img)
	}

	var allDiffs []float64

	// Calculate diffs for each dimension group
	for _, group := range imageGroups {
		if len(group) >= 2 {
			// Compare all unique pairs in this group
			for i := 0; i < len(group); i++ {
				for j := i + 1; j < len(group); j++ {
					diff := calculateImageDiff(group[i], group[j])
					if diff >= 0 { // Valid diff calculation
						allDiffs = append(allDiffs, diff)
					}
				}
			}
		}
	}

	if len(allDiffs) == 0 {
		return 0, 0, false
	}

	// Find min and max
	minDiff := allDiffs[0]
	maxDiff := allDiffs[0]
	for _, diff := range allDiffs {
		if diff < minDiff {
			minDiff = diff
		}
		if diff > maxDiff {
			maxDiff = diff
		}
	}

	return minDiff, maxDiff, true
}

// calculateDiffRangeFromImages calculates the minimum and maximum diff percentages from actual image data
func calculateDiffRangeFromImages(images []EmbeddedImage) (float64, float64, bool) {
	if len(images) < 2 {
		return 0, 0, false
	}

	// Group images by dimensions
	imageGroups := make(map[string][]EmbeddedImage)
	for _, img := range images {
		key := fmt.Sprintf("%dx%d", img.Width, img.Height)
		imageGroups[key] = append(imageGroups[key], img)
	}

	var allDiffs []float64

	// Calculate diffs for each dimension group
	for _, group := range imageGroups {
		if len(group) >= 2 {
			// Compare all unique pairs in this group
			for i := 0; i < len(group); i++ {
				for j := i + 1; j < len(group); j++ {
					diff := calculateImageDiff(group[i], group[j])
					if diff >= 0 { // Valid diff calculation
						allDiffs = append(allDiffs, diff)
					}
				}
			}
		}
	}

	if len(allDiffs) == 0 {
		return 0, 0, false
	}

	// Find min and max
	minDiff := allDiffs[0]
	maxDiff := allDiffs[0]
	for _, diff := range allDiffs {
		if diff < minDiff {
			minDiff = diff
		}
		if diff > maxDiff {
			maxDiff = diff
		}
	}

	return minDiff, maxDiff, true
}

// getCardImagesForDiffCalculation retrieves the actual images for a card to calculate diff percentages
// This is a simplified version that uses a more direct approach
func getCardImagesForDiffCalculation(stackName string, cardID uint32) []EmbeddedImage {
	// For now, we'll use a simplified approach that doesn't require re-extracting CARD data
	// In a full implementation, you would cache the image data during the initial extraction
	// and retrieve it here for diff calculation

	// This is a placeholder that returns empty images
	// The real implementation would need to:
	// 1. Cache image data during HTML generation
	// 2. Retrieve cached data here for diff calculation
	// 3. Or re-extract the CARD file (which is expensive)

	return []EmbeddedImage{}
}

// calculateImageDiff calculates the percentage difference between two images
func calculateImageDiff(img1, img2 EmbeddedImage) float64 {
	// Images must have the same dimensions to be comparable
	if img1.Width != img2.Width || img1.Height != img2.Height {
		return -1 // Invalid comparison
	}

	// Decode base64 images
	img1Data, err := base64.StdEncoding.DecodeString(img1.Base64Data)
	if err != nil {
		return -1
	}

	img2Data, err := base64.StdEncoding.DecodeString(img2.Base64Data)
	if err != nil {
		return -1
	}

	img1Decoded, err := imaging.Decode(bytes.NewReader(img1Data))
	if err != nil {
		return -1
	}
	img2Decoded, err := imaging.Decode(bytes.NewReader(img2Data))
	if err != nil {
		return -1
	}
	diff, err := imagediff.Compare(img1Decoded, img2Decoded)
	if err != nil {
		return -1
	}
	return diff
}

// calculateByteDiff performs a byte-by-byte comparison with tolerance
func calculateByteDiff(data1, data2 []byte) float64 {
	if len(data1) != len(data2) {
		return 100.0 // Completely different
	}

	differentBytes := 0
	totalBytes := len(data1)

	// Compare bytes with tolerance for compression differences
	for i := 0; i < totalBytes; i++ {
		if abs(int(data1[i])-int(data2[i])) > 5 { // Reduced tolerance
			differentBytes++
		}
	}

	if totalBytes == 0 {
		return 0
	}

	return (float64(differentBytes) / float64(totalBytes)) * 100.0
}

// calculatePixelDiff compares two decoded images pixel by pixel
func calculatePixelDiff(img1, img2 image.Image) float64 {
	bounds1 := img1.Bounds()
	bounds2 := img2.Bounds()

	// Check if images have the same dimensions
	if bounds1.Dx() != bounds2.Dx() || bounds1.Dy() != bounds2.Dy() {
		return 100.0
	}

	differentPixels := 0
	totalPixels := bounds1.Dx() * bounds1.Dy()

	// Compare pixels with color tolerance
	for y := bounds1.Min.Y; y < bounds1.Max.Y; y++ {
		for x := bounds1.Min.X; x < bounds1.Max.X; x++ {
			r1, g1, b1, a1 := img1.At(x, y).RGBA()
			r2, g2, b2, a2 := img2.At(x, y).RGBA()

			// Convert to 8-bit values
			r1, g1, b1, a1 = r1>>8, g1>>8, b1>>8, a1>>8
			r2, g2, b2, a2 = r2>>8, g2>>8, b2>>8, a2>>8

			// Check if pixels are significantly different (using same threshold as JavaScript)
			if abs(int(r1)-int(r2)) > 10 || abs(int(g1)-int(g2)) > 10 ||
				abs(int(b1)-int(b2)) > 10 || abs(int(a1)-int(a2)) > 10 {
				differentPixels++
			}
		}
	}

	if totalPixels == 0 {
		return 0
	}

	return (float64(differentPixels) / float64(totalPixels)) * 100.0
}

// abs returns the absolute value of an integer
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// GetNavigationMenu returns the navigation menu for a specific card.
func (e *HTMLExporter) GetNavigationMenu(currentStackName string, currentCardID uint32, currentDirectory string) []NavigationItem {
	e.cardsLock.RLock()
	defer e.cardsLock.RUnlock()
	menu := make([]NavigationItem, len(e.allCards))
	for i, card := range e.allCards {
		menu[i] = card
		menu[i].IsCurrent = (card.StackName == currentStackName && card.CardID == currentCardID)

		// Calculate the correct relative path from current directory to target card
		if card.Directory == currentDirectory {
			// Same directory, just use filename
			menu[i].FileName = card.FileName
		} else {
			// Different directory, calculate relative path
			relPath, err := filepath.Rel(currentDirectory, filepath.Join(card.Directory, card.FileName))
			if err != nil {
				// Fallback to absolute path if relative path calculation fails
				menu[i].FileName = filepath.Join(card.Directory, card.FileName)
			} else {
				menu[i].FileName = relPath
			}
		}
	}

	// Sort the menu by stack order first, then by card ID in numerical order
	sort.Slice(menu, func(i, j int) bool {
		// Get stack info for both cards
		stackInfoI := constants.GetStackInfoByName(menu[i].StackName)
		stackInfoJ := constants.GetStackInfoByName(menu[j].StackName)

		// If both stacks have info, sort by order
		if stackInfoI != nil && stackInfoJ != nil {
			if stackInfoI.Order != stackInfoJ.Order {
				return stackInfoI.Order < stackInfoJ.Order
			}
		} else if stackInfoI != nil {
			// Stack I has info, stack J doesn't - stack I comes first
			return true
		} else if stackInfoJ != nil {
			// Stack J has info, stack I doesn't - stack J comes first
			return false
		} else {
			// Neither has info, fall back to alphabetical sorting
			stackI := strings.ToLower(menu[i].StackName)
			stackJ := strings.ToLower(menu[j].StackName)
			if stackI != stackJ {
				return stackI < stackJ
			}
		}

		// If stack names are the same, sort by card ID numerically
		return menu[i].CardID < menu[j].CardID
	})

	return menu
}

// HTMLCardData represents the data structure for HTML card export
type HTMLCardData struct {
	CardName       string
	StackName      string
	CardID         uint32
	SourceFile     string
	Metadata       HTMLCardMetadata
	Structure      HTMLCardStructure
	Hotspots       []HTMLHotspot
	PictureList    []HTMLPicture
	MainScript     *HTMLMainScript
	EmbeddedImages []EmbeddedImage
	NavigationMenu []NavigationItem
	CSS            template.CSS
	JavaScript     template.JS
}

// NavigationItem represents a card in the navigation menu
type NavigationItem struct {
	StackName      string
	CardID         uint32
	CardName       string
	CardCode       uint32
	FileName       string
	Directory      string
	IsCurrent      bool
	Color          string
	HasGoToStack   bool    // Indicates if this card contains "go to stack" commands
	ImageCount     int     // Number of images in this card
	HotspotCount   int     // Number of hotspots in this card
	ScriptSize     int     // Total script size in bytes
	DiffMin        float64 // Minimum diff percentage for this card
	DiffMax        float64 // Maximum diff percentage for this card
	HasComparisons bool    // Whether this card has image comparisons
}

// getStackColor returns a color for a given stack name
func getStackColor(stackName string) string {
	// Try to get color from the stack registry first
	if stackInfo := constants.GetStackInfoByName(stackName); stackInfo != nil {
		return stackInfo.Color
	}

	// Fallback colors for stacks not in the registry
	fallbackColors := map[string]string{
		"survey island": "#c586c0", // Purple
		"crater island": "#51cf66", // Green
		"dome island":   "#ffd93d", // Bright Yellow
		"gehn's lab":    "#ff8e8e", // Light Red
		"library":       "#74c0fc", // Light Blue
		"gallery":       "#ffd43b", // Gold
		"mystery":       "#be4bdb", // Magenta
		"secret":        "#20c997", // Teal
		"hidden":        "#868e96", // Gray
		"test":          "#adb5bd", // Light Gray
		"debug":         "#495057", // Dark Gray
	}

	if color, exists := fallbackColors[strings.ToLower(stackName)]; exists {
		return color
	}

	// Default color for unknown stacks - generate based on string hash
	return generateColorFromString(stackName)
}

// generateColorFromString generates a consistent color from a string
func generateColorFromString(s string) string {
	hash := 0
	for _, char := range s {
		hash = ((hash << 5) - hash) + int(char)
		hash = hash & 0xFFFFFFFF // Convert to 32-bit integer
	}

	// Generate RGB values from hash
	r := (hash & 0xFF0000) >> 16
	g := (hash & 0x00FF00) >> 8
	b := hash & 0x0000FF

	// Ensure minimum brightness for readability
	if r+g+b < 300 {
		r = (r + 100) % 256
		g = (g + 100) % 256
		b = (b + 100) % 256
	}

	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// EmbeddedImage represents an image embedded in the HTML
type EmbeddedImage struct {
	Filename    string
	Base64Data  string
	MimeType    string
	Description string
	Width       int
	Height      int
}

// HTMLCardMetadata represents card metadata for HTML
type HTMLCardMetadata struct {
	Name        string
	SourceStack string
	ID          uint32
	Tag         string
	Size        uint32
	CardCode    uint32 // Global card code from RMAP resource
}

// HTMLCardStructure represents card structure for HTML
type HTMLCardStructure struct {
	NameRecord   int16
	ZipModePlace uint16
	ScriptSize   uint32
}

// HTMLHotspot represents a hotspot for HTML display
type HTMLHotspot struct {
	ID          int
	BLSTID      uint16
	NameRecord  int16
	Rectangle   HTMLRectangle
	MouseCursor uint16
	Index       uint16
	Type        string
	ScriptSize  uint32
	HexDump     string
	Script      *HTMLScript
}

// HTMLRectangle represents rectangle coordinates for HTML
type HTMLRectangle struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

// HTMLScript represents a parsed script for HTML display
type HTMLScript struct {
	HandlerCount int
	Handlers     []HTMLHandler
	Error        string
}

// HTMLHandler represents a script handler for HTML display
type HTMLHandler struct {
	ID           int
	EventType    uint16
	EventName    string
	CommandCount int
	Commands     []HTMLCommand
}

// HTMLCommand represents a script command for HTML display
type HTMLCommand struct {
	ID       int
	Cmd      uint16
	ArgCount uint16
	Text     string
	RawArgs  []uint16
	HexDump  string
}

// HTMLPicture represents a picture for HTML display
type HTMLPicture struct {
	ID        int
	Index     uint16
	ImageName string
	TBmpID    uint16
	Rectangle HTMLRectangle
}

// HTMLMainScript represents the main script for HTML display
type HTMLMainScript struct {
	HexDump      string
	ParsedScript *HTMLScript
}

// ExportCardFromXML exports a CARD resource from XML data as an interactive HTML file.
func (e *HTMLExporter) ExportCardFromXML(xmlCard interface{}, cardFile string) error {
	// Ensure navigation menu is populated before generating HTML
	// This ensures that all cards are available for navigation
	e.cardsLock.RLock()
	needsPopulate := len(e.allCards) == 0
	e.cardsLock.RUnlock()
	if needsPopulate {
		// Navigation menu is not populated yet, populate it from the extraction directory
		extractionDir := filepath.Dir(filepath.Dir(cardFile)) // Go up two levels to get extraction root
		if e.cardsOutputRoot != "" {
			extractionDir = e.cardsOutputRoot
		}
		e.PopulateNavigationMenuFromCARDs(extractionDir)
	}

	// Convert XML data to HTML data structure
	htmlData := e.convertXMLCardToHTMLData(xmlCard, cardFile)

	// Generate HTML content
	htmlContent := e.generateCardHTML(htmlData)

	// Create output filename
	filename, err := e.resolveHTMLOutputPath(cardFile)
	if err != nil {
		return fmt.Errorf("could not resolve HTML output path: %v", err)
	}

	// Write HTML file
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("could not create HTML file '%s': %v", filename, err)
	}
	defer file.Close()

	_, err = file.WriteString(htmlContent)
	if err != nil {
		return fmt.Errorf("could not write HTML content: %v", err)
	}

	// Force garbage collection after HTML generation to manage memory
	runtime.GC()

	return nil
}

func (e *HTMLExporter) resolveHTMLOutputPath(cardFile string) (string, error) {
	if e.htmlOutputRoot == "" {
		return strings.TrimSuffix(cardFile, ".CARD") + ".html", nil
	}

	cardBase := strings.TrimSuffix(filepath.Base(cardFile), ".CARD") + ".html"
	targetDir := e.htmlOutputRoot

	if e.cardsOutputRoot != "" {
		cardPath := cardFile
		if !filepath.IsAbs(cardPath) {
			cwd, err := os.Getwd()
			if err != nil {
				return "", err
			}
			cardPath = filepath.Join(cwd, cardPath)
		}
		relDir, err := filepath.Rel(e.cardsOutputRoot, filepath.Dir(cardPath))
		if err == nil && relDir != "." && !strings.HasPrefix(relDir, "..") {
			targetDir = filepath.Join(e.htmlOutputRoot, relDir)
		}
	}

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(targetDir, cardBase), nil
}

// findCardImages finds image files for a given card based on picture list.
func (e *HTMLExporter) findCardImages(pictureList []HTMLPicture, stackName string) []EmbeddedImage {
	var images []EmbeddedImage

	// Initialize image path cache if not already done
	if err := e.initializeImagePathCache(); err != nil {
		logger.S().Warnf("Could not initialize image path cache: %v", err)
		return images
	}

	// Pre-allocate slice with estimated capacity
	images = make([]EmbeddedImage, 0, len(pictureList))

	for _, picture := range pictureList {
		if picture.ImageName == "" {
			continue
		}

		// Look for PNG file with the image name
		imageFileName := picture.ImageName + ".png"

		// Get file path from cache
		e.imagePathCacheMutex.RLock()
		imagePath, found := e.imagePathCache[imageFileName]
		e.imagePathCacheMutex.RUnlock()

		if !found || imagePath == "" {
			continue
		}

		// Read and encode the image
		imageData, err := os.ReadFile(imagePath)
		if err != nil {
			logger.S().Warnf("Could not read image file %s: %v", imagePath, err)
			continue
		}

		// Extract image dimensions
		img, _, err := image.DecodeConfig(bytes.NewReader(imageData))
		width, height := 0, 0
		if err == nil {
			width = img.Width
			height = img.Height
		}

		base64Data := base64.StdEncoding.EncodeToString(imageData)
		filename := filepath.Base(imagePath)

		// Create description from image name
		description := extractImageDescriptionFromName(picture.ImageName)

		images = append(images, EmbeddedImage{
			Filename:    filename,
			Base64Data:  base64Data,
			MimeType:    "image/png",
			Description: description,
			Width:       width,
			Height:      height,
		})

		// Force garbage collection after each image to manage memory
		if len(images)%5 == 0 {
			runtime.GC()
		}
	}

	return images
}

// findImageRecursively searches for an image file recursively in a directory
func findImageRecursively(dir, filename string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())

		if entry.IsDir() {
			// Recursively search subdirectories
			if found := findImageRecursively(path, filename); found != "" {
				return found
			}
		} else if entry.Name() == filename {
			// Found the image file
			return path
		}
	}

	return ""
}

// Optimized string manipulation functions

// replaceUnderscoresOptimized replaces underscores with spaces in a single pass
func replaceUnderscoresOptimized(input string) string {
	if !strings.Contains(input, "_") {
		return input // Early exit if no underscores
	}

	var result strings.Builder
	result.Grow(len(input))

	for _, char := range input {
		if char == '_' {
			result.WriteByte(' ')
		} else {
			result.WriteRune(char)
		}
	}

	return result.String()
}

// titleCaseOptimized performs title case conversion more efficiently
func titleCaseOptimized(input string) string {
	if len(input) == 0 {
		return input
	}

	var result strings.Builder
	result.Grow(len(input))

	// Convert first character to uppercase
	if input[0] >= 'a' && input[0] <= 'z' {
		result.WriteByte(input[0] - 32)
	} else {
		result.WriteByte(input[0])
	}

	// Convert rest of string, making first letter of each word uppercase
	capitalizeNext := false
	for i := 1; i < len(input); i++ {
		if input[i] == ' ' {
			capitalizeNext = true
			result.WriteByte(input[i])
		} else if capitalizeNext && input[i] >= 'a' && input[i] <= 'z' {
			result.WriteByte(input[i] - 32)
			capitalizeNext = false
		} else if capitalizeNext && input[i] >= 'A' && input[i] <= 'Z' {
			result.WriteByte(input[i])
			capitalizeNext = false
		} else {
			result.WriteByte(input[i])
			capitalizeNext = false
		}
	}

	return result.String()
}

// extractImageDescriptionFromName creates a human-readable description from the image name
func extractImageDescriptionFromName(imageName string) string {
	// Replace underscores with spaces and capitalize (optimized)
	description := replaceUnderscoresOptimized(imageName)
	description = titleCaseOptimized(description)

	return description
}

// extractImageDescription extracts a human-readable description from the image filename
func extractImageDescription(filename string, cardID uint32) string {
	// Remove card ID prefix and file extension
	cardIDStr := fmt.Sprintf("%d_", cardID)
	description := strings.TrimPrefix(filename, cardIDStr)
	description = strings.TrimSuffix(description, ".png")

	// Replace underscores with spaces and capitalize (optimized)
	description = replaceUnderscoresOptimized(description)
	description = titleCaseOptimized(description)

	return description
}

// convertXMLCardToHTMLData converts XML card data to HTMLCardData.
func (e *HTMLExporter) convertXMLCardToHTMLData(xmlCard interface{}, cardFile string) *HTMLCardData {
	htmlData := newHTMLCardData(cardFile)
	populateXMLCardData(htmlData, cardFile, e.registry)
	finalizeHTMLCardData(e, htmlData)
	return htmlData
}

func newHTMLCardData(cardFile string) *HTMLCardData {
	return &HTMLCardData{
		CardName:   filepath.Base(cardFile),
		SourceFile: cardFile,
	}
}

func populateXMLCardData(htmlData *HTMLCardData, cardFile string, registry *Registry) {
	if contentStr, ok := readCardContent(cardFile); ok {
		parseXMLCardContent(htmlData, contentStr, registry)
		return
	}

	htmlData.Metadata = HTMLCardMetadata{
		Name: filepath.Base(cardFile),
		Tag:  "CARD",
	}
}

func finalizeHTMLCardData(exporter *HTMLExporter, htmlData *HTMLCardData) {
	htmlData.EmbeddedImages = exporter.findCardImages(htmlData.PictureList, htmlData.StackName)
	exporter.UpdateCardMetricsWithImages(
		htmlData.StackName,
		htmlData.CardID,
		len(htmlData.EmbeddedImages),
		len(htmlData.Hotspots),
		int(htmlData.Metadata.Size),
		htmlData.EmbeddedImages,
	)
	htmlData.CSS = getCardHTMLCSS()
	htmlData.JavaScript = getCardHTMLJavaScript()
}

func readCardContent(cardFile string) (string, bool) {
	content, err := os.ReadFile(cardFile)
	if err != nil {
		return "", false
	}
	return string(content), true
}

func parseXMLCardContent(htmlData *HTMLCardData, contentStr string, registry *Registry) {
	parseXMLMetadata(htmlData, contentStr, registry)
	parseXMLStructure(htmlData, contentStr)
	parseXMLHotspots(htmlData, contentStr)
	parseXMLPictureList(htmlData, contentStr)
	parseXMLMainScript(htmlData, contentStr)
}

func parseXMLMetadata(htmlData *HTMLCardData, contentStr string, registry *Registry) {
	if nameMatch := namePattern.FindStringSubmatch(contentStr); len(nameMatch) > 1 {
		htmlData.Metadata.Name = nameMatch[1]
	}
	if sourceStackMatch := sourceStackPattern.FindStringSubmatch(contentStr); len(sourceStackMatch) > 1 {
		htmlData.Metadata.SourceStack = sourceStackMatch[1]
		htmlData.StackName = sourceStackMatch[1]
	}
	if idMatch := idPattern.FindStringSubmatch(contentStr); len(idMatch) > 1 {
		if id, err := strconv.ParseUint(idMatch[1], 10, 32); err == nil {
			htmlData.Metadata.ID = uint32(id)
			htmlData.CardID = uint32(id)
		}
	}
	if cardCodeMatch := cardCodePattern.FindStringSubmatch(contentStr); len(cardCodeMatch) > 1 {
		if cardCode, err := strconv.ParseUint(cardCodeMatch[1], 10, 32); err == nil {
			htmlData.Metadata.CardCode = uint32(cardCode)
		}
	} else if htmlData.Metadata.SourceStack != "" && htmlData.Metadata.ID != 0 && registry != nil {
		htmlData.Metadata.CardCode = registry.GetCardCodeByStackAndID(htmlData.Metadata.SourceStack, uint16(htmlData.Metadata.ID))
	}
	if sizeMatch := sizePattern.FindStringSubmatch(contentStr); len(sizeMatch) > 1 {
		if size, err := strconv.ParseUint(sizeMatch[1], 10, 32); err == nil {
			htmlData.Metadata.Size = uint32(size)
		}
	}
}

func parseXMLStructure(htmlData *HTMLCardData, contentStr string) {
	if nameRecordMatch := nameRecordPattern.FindStringSubmatch(contentStr); len(nameRecordMatch) > 1 {
		if nameRecord, err := strconv.ParseInt(nameRecordMatch[1], 10, 16); err == nil {
			htmlData.Structure.NameRecord = int16(nameRecord)
		}
	}
	if zipModePlaceMatch := zipModePlacePattern.FindStringSubmatch(contentStr); len(zipModePlaceMatch) > 1 {
		if zipModePlace, err := strconv.ParseUint(zipModePlaceMatch[1], 10, 16); err == nil {
			htmlData.Structure.ZipModePlace = uint16(zipModePlace)
		}
	}
	if scriptSizeMatch := scriptSizePattern.FindStringSubmatch(contentStr); len(scriptSizeMatch) > 1 {
		if scriptSize, err := strconv.ParseUint(scriptSizeMatch[1], 10, 32); err == nil {
			htmlData.Structure.ScriptSize = uint32(scriptSize)
		}
	}
}

func parseXMLHotspots(htmlData *HTMLCardData, contentStr string) {
	hotspotMatches := hotspotPattern.FindAllStringSubmatch(contentStr, -1)
	for i, match := range hotspotMatches {
		if len(match) < 3 {
			continue
		}
		htmlHotspot, ok := parseHotspotFromContent(match[2], i+1)
		if ok {
			htmlData.Hotspots = append(htmlData.Hotspots, htmlHotspot)
		}
	}
}

func parseHotspotFromContent(hotspotContent string, id int) (HTMLHotspot, bool) {
	htmlHotspot := HTMLHotspot{ID: id}

	if blstIdMatch := blstIdPattern.FindStringSubmatch(hotspotContent); len(blstIdMatch) > 1 {
		if blstId, err := strconv.ParseUint(blstIdMatch[1], 10, 16); err == nil {
			htmlHotspot.BLSTID = uint16(blstId)
		}
	}
	if nameRecordMatch := nameRecordPattern.FindStringSubmatch(hotspotContent); len(nameRecordMatch) > 1 {
		if nameRecord, err := strconv.ParseInt(nameRecordMatch[1], 10, 16); err == nil {
			htmlHotspot.NameRecord = int16(nameRecord)
		}
	}
	if typeMatch := typePattern.FindStringSubmatch(hotspotContent); len(typeMatch) > 1 {
		htmlHotspot.Type = typeMatch[1]
	}
	if scriptSizeMatch := scriptSizePattern.FindStringSubmatch(hotspotContent); len(scriptSizeMatch) > 1 {
		if scriptSize, err := strconv.ParseUint(scriptSizeMatch[1], 10, 32); err == nil {
			htmlHotspot.ScriptSize = uint32(scriptSize)
		}
	}
	if mouseCursorMatch := mouseCursorPattern.FindStringSubmatch(hotspotContent); len(mouseCursorMatch) > 1 {
		if mouseCursor, err := strconv.ParseUint(mouseCursorMatch[1], 10, 16); err == nil {
			htmlHotspot.MouseCursor = uint16(mouseCursor)
		}
	}
	if indexMatch := hotspotIndexPattern.FindStringSubmatch(hotspotContent); len(indexMatch) > 1 {
		if index, err := strconv.ParseUint(indexMatch[1], 10, 16); err == nil {
			htmlHotspot.Index = uint16(index)
		}
	}

	if rectMatch := rectanglePattern.FindStringSubmatch(hotspotContent); len(rectMatch) > 1 {
		htmlHotspot.Rectangle = parseRectangle(rectMatch[1])
	}

	if hexDumpMatch := hexDumpPattern.FindStringSubmatch(hotspotContent); len(hexDumpMatch) > 1 {
		htmlHotspot.HexDump = buildHexDump(hexDumpMatch[1], hotspotContent)
	}

	if scriptMatch := scriptPattern.FindStringSubmatch(hotspotContent); len(scriptMatch) > 1 {
		htmlHotspot.Script = parseScriptFromXML(scriptMatch[1])
	}

	return htmlHotspot, true
}

func parseRectangle(rectContent string) HTMLRectangle {
	rect := HTMLRectangle{}
	if leftMatch := leftPattern.FindStringSubmatch(rectContent); len(leftMatch) > 1 {
		if left, err := strconv.ParseInt(leftMatch[1], 10, 16); err == nil {
			rect.Left = int16(left)
		}
	}
	if topMatch := topPattern.FindStringSubmatch(rectContent); len(topMatch) > 1 {
		if top, err := strconv.ParseInt(topMatch[1], 10, 16); err == nil {
			rect.Top = int16(top)
		}
	}
	if rightMatch := rightPattern.FindStringSubmatch(rectContent); len(rightMatch) > 1 {
		if right, err := strconv.ParseInt(rightMatch[1], 10, 16); err == nil {
			rect.Right = int16(right)
		}
	}
	if bottomMatch := bottomPattern.FindStringSubmatch(rectContent); len(bottomMatch) > 1 {
		if bottom, err := strconv.ParseInt(bottomMatch[1], 10, 16); err == nil {
			rect.Bottom = int16(bottom)
		}
	}
	return rect
}

func buildHexDump(rawHexDump, content string) string {
	if scriptMatch := scriptPattern.FindStringSubmatch(content); len(scriptMatch) > 1 {
		return generateInteractiveHexDumpFromXML(rawHexDump, scriptMatch[1])
	}
	return rawHexDump
}

func parseXMLPictureList(htmlData *HTMLCardData, contentStr string) {
	pictureListMatch := pictureListPattern.FindStringSubmatch(contentStr)
	if len(pictureListMatch) <= 1 {
		return
	}

	recordMatches := recordPattern.FindAllStringSubmatch(pictureListMatch[1], -1)
	for _, match := range recordMatches {
		if len(match) < 3 {
			continue
		}
		htmlPicture, ok := parsePictureRecord(match[1], match[2])
		if ok {
			htmlData.PictureList = append(htmlData.PictureList, htmlPicture)
		}
	}
}

func parsePictureRecord(recordID, recordContent string) (HTMLPicture, bool) {
	htmlPicture := HTMLPicture{}
	if id, err := strconv.Atoi(recordID); err == nil {
		htmlPicture.ID = id
	}

	if imageMatch := imagePattern.FindStringSubmatch(recordContent); len(imageMatch) > 1 {
		htmlPicture.ImageName = imageMatch[1]
	}
	if indexMatch := indexPattern.FindStringSubmatch(recordContent); len(indexMatch) > 1 {
		if index, err := strconv.ParseUint(indexMatch[1], 10, 16); err == nil {
			htmlPicture.Index = uint16(index)
		}
	}
	if tBmpMatch := tBmpPattern.FindStringSubmatch(recordContent); len(tBmpMatch) > 1 {
		if tBmpId, err := strconv.ParseUint(tBmpMatch[1], 10, 16); err == nil {
			htmlPicture.TBmpID = uint16(tBmpId)
		}
	}
	if rectMatch := rectanglePattern.FindStringSubmatch(recordContent); len(rectMatch) > 1 {
		htmlPicture.Rectangle = parseRectangle(rectMatch[1])
	}

	return htmlPicture, true
}

func parseXMLMainScript(htmlData *HTMLCardData, contentStr string) {
	mainScriptMatch := mainScriptPattern.FindStringSubmatch(contentStr)
	if len(mainScriptMatch) <= 1 {
		return
	}

	mainScriptContent := mainScriptMatch[1]
	htmlData.MainScript = &HTMLMainScript{}

	if hexDumpMatch := hexDumpPattern.FindStringSubmatch(mainScriptContent); len(hexDumpMatch) > 1 {
		rawHexDump := hexDumpMatch[1]
		if parsedScriptMatch := parsedScriptPattern.FindStringSubmatch(mainScriptContent); len(parsedScriptMatch) > 1 {
			parsedScriptContent := parsedScriptMatch[1]
			htmlData.MainScript.HexDump = generateInteractiveHexDumpFromXML(rawHexDump, parsedScriptContent)
			htmlData.MainScript.ParsedScript = parseScriptFromXML(parsedScriptContent)
		} else {
			htmlData.MainScript.HexDump = rawHexDump
		}
	}
}

// parseScriptFromXML parses script data from XML content
func parseScriptFromXML(scriptContent string) *HTMLScript {
	htmlScript := &HTMLScript{}

	// Extract handler count
	if handlerCountMatch := handlerCountPattern.FindStringSubmatch(scriptContent); len(handlerCountMatch) > 1 {
		if handlerCount, err := strconv.Atoi(handlerCountMatch[1]); err == nil {
			htmlScript.HandlerCount = handlerCount
		}
	}

	// Extract handlers
	handlerMatches := handlerPattern.FindAllStringSubmatch(scriptContent, -1)
	for _, match := range handlerMatches {
		if len(match) >= 5 {
			handlerContent := match[4]
			htmlHandler := HTMLHandler{}

			if id, err := strconv.Atoi(match[1]); err == nil {
				htmlHandler.ID = id
			}
			if eventType, err := strconv.ParseUint(match[2], 10, 16); err == nil {
				htmlHandler.EventType = uint16(eventType)
			}
			htmlHandler.EventName = match[3]

			// Extract command count
			if commandCountMatch := commandCountPattern.FindStringSubmatch(handlerContent); len(commandCountMatch) > 1 {
				if commandCount, err := strconv.Atoi(commandCountMatch[1]); err == nil {
					htmlHandler.CommandCount = commandCount
				}
			}

			// Extract commands
			commandMatches := commandPattern.FindAllStringSubmatch(handlerContent, -1)
			for _, cmdMatch := range commandMatches {
				if len(cmdMatch) >= 5 {
					htmlCommand := HTMLCommand{}

					if id, err := strconv.Atoi(cmdMatch[1]); err == nil {
						htmlCommand.ID = id
					}
					if cmd, err := strconv.ParseUint(cmdMatch[2], 10, 16); err == nil {
						htmlCommand.Cmd = uint16(cmd)
					}
					if argCount, err := strconv.ParseUint(cmdMatch[3], 10, 16); err == nil {
						htmlCommand.ArgCount = uint16(argCount)
					}
					htmlCommand.Text = cmdMatch[4]

					htmlHandler.Commands = append(htmlHandler.Commands, htmlCommand)
				}
			}

			htmlScript.Handlers = append(htmlScript.Handlers, htmlHandler)
		}
	}

	return htmlScript
}

// generateCommandHexDump generates a hex dump for command arguments
func generateCommandHexDump(cmd ScriptCommand) string {
	if len(cmd.Args) == 0 {
		return ""
	}

	var result strings.Builder
	result.Grow(len(cmd.Args) * 5) // Each hex value is 4 chars + 1 space

	for i, arg := range cmd.Args {
		if i > 0 {
			result.WriteByte(' ')
		}
		result.WriteString(fmt.Sprintf("%04x", arg))
	}
	return result.String()
}

// generateInteractiveHexDump generates an interactive hex dump with highlighting for parsed commands
func generateInteractiveHexDump(scriptData []byte, script *ScriptResource) string {
	if len(scriptData) == 0 {
		return ""
	}

	// Convert bytes to hex string
	hexBytes := make([]string, len(scriptData))
	for i, b := range scriptData {
		hexBytes[i] = fmt.Sprintf("%02x", b)
	}

	// If we have parsed script data, create interactive highlighting
	if script != nil && len(script.Handlers) > 0 {
		return generateHighlightedHexDump(hexBytes, script)
	}

	// Fallback to simple hex dump
	var result strings.Builder
	result.Grow(len(hexBytes) * 3) // Each hex byte is 2 chars + 1 space

	for i, hexByte := range hexBytes {
		if i > 0 {
			result.WriteByte(' ')
		}
		result.WriteString(hexByte)
	}
	return result.String()
}

// generateHighlightedHexDump creates a table layout with hex on left and descriptions on right
func generateHighlightedHexDump(hexBytes []string, script *ScriptResource) string {
	var result strings.Builder
	offset := 0

	result.WriteString(`<table class="hex-table">`)
	result.WriteString(`<thead><tr><th>Hex Data</th><th>Description</th></tr></thead>`)
	result.WriteString(`<tbody>`)

	// Start with handler count (first 2 bytes)
	if len(hexBytes) >= 2 {
		result.WriteString(fmt.Sprintf(`<tr><td class="hex-header">%s %s</td><td>Handler Count: %d</td></tr>`,
			hexBytes[0], hexBytes[1], len(script.Handlers)))
		result.WriteString(`<tr><td class="hex-separator" colspan="2"></td></tr>`)
		offset = 2
	}

	// Process each event/handler
	for eventIndex, event := range script.Handlers {
		// Add separator between events (except before the first one)
		if eventIndex > 0 {
			result.WriteString(`<tr><td class="hex-separator" colspan="2"></td></tr>`)
		}

		// Event header (4 bytes: event type + command count)
		if offset+3 < len(hexBytes) {
			result.WriteString(fmt.Sprintf(`<tr><td class="hex-event">%s %s %s %s</td><td>Event %d: %s (Type %d, Commands %d)</td></tr>`,
				hexBytes[offset], hexBytes[offset+1], hexBytes[offset+2], hexBytes[offset+3],
				eventIndex+1, event.EventName, event.EventType, len(event.Commands)))
			offset += 4
		}

		// Process each command in the event
		for cmdIndex, cmd := range event.Commands {
			// Command header (4 bytes: command + arg count)
			if offset+3 < len(hexBytes) {
				result.WriteString(fmt.Sprintf(`<tr><td class="hex-command">%s %s %s %s</td><td>Command %d: %s</td></tr>`,
					hexBytes[offset], hexBytes[offset+1], hexBytes[offset+2], hexBytes[offset+3],
					cmdIndex+1, generateCommandDescription(cmd)))
				offset += 4
			}

			// Command arguments (2 bytes per argument)
			argBytes := len(cmd.Args) * 2
			if offset+argBytes-1 < len(hexBytes) {
				argHex := make([]string, argBytes)
				for i := 0; i < argBytes; i++ {
					argHex[i] = hexBytes[offset+i]
				}
				result.WriteString(fmt.Sprintf(`<tr><td class="hex-args">%s</td><td>%s<br>%s</td></tr>`,
					strings.Join(argHex, " "), generateArgumentsLabel(cmd.Args), generateArgumentsDescription(cmd.Args)))
				offset += argBytes
			}
		}
	}

	// Add any remaining unparsed bytes
	if offset < len(hexBytes) {
		remaining := hexBytes[offset:]
		result.WriteString(fmt.Sprintf(`<tr><td class="hex-unknown">%s</td><td>Unparsed data</td></tr>`,
			strings.Join(remaining, " ")))
	}

	result.WriteString(`</tbody></table>`)
	return result.String()
}

// generateCommandDescriptionFromNumber creates a human-readable description of a command from its number
func generateCommandDescriptionFromNumber(cmdNum uint16) string {
	switch cmdNum {
	case 1:
		return "Draw tBMP"
	case 2:
		return "Go to card"
	case 7:
		return "Set variable"
	case 8:
		return "Switch (conditional)"
	case 12:
		return "Unknown command 12"
	case 13:
		return "Set cursor to"
	case 14:
		return "Pause"
	case 17:
		return "Call external command"
	case 18:
		return "Transition"
	case 19:
		return "Reload card"
	case 20:
		return "Disable screen update"
	case 21:
		return "Enable screen update"
	case 24:
		return "Increment variable"
	case 27:
		return "Go to stack"
	case 28:
		return "Unknown command 28"
	case 29:
		return "Unknown command 29"
	case 31:
		return "Unknown command 31"
	case 32:
		return "Play foreground movie"
	case 39:
		return "Activate PLST"
	case 43:
		return "Activate BLST"
	case 46:
		return "Activate MLST"
	default:
		return fmt.Sprintf("Command %d", cmdNum)
	}
}

// generateCommandDescription creates a human-readable description of a command
func generateCommandDescription(cmd ScriptCommand) string {
	switch cmd.Cmd {
	case 1:
		return "Draw tBMP"
	case 2:
		return "Go to card"
	case 7:
		return "Set variable"
	case 8:
		return "Switch (conditional)"
	case 12:
		return "Unknown command 12"
	case 13:
		return "Set cursor to"
	case 14:
		return "Pause"
	case 17:
		return "Call external command"
	case 18:
		return "Transition"
	case 19:
		return "Reload card"
	case 20:
		return "Disable screen update"
	case 21:
		return "Enable screen update"
	case 24:
		return "Increment variable"
	case 27:
		return "Go to stack"
	case 28:
		return "Unknown command 28"
	case 29:
		return "Unknown command 29"
	case 31:
		return "Unknown command 31"
	case 32:
		return "Play foreground movie"
	case 39:
		return "Activate PLST"
	case 43:
		return "Activate BLST"
	case 46:
		return "Activate MLST"
	default:
		return fmt.Sprintf("Command %d", cmd.Cmd)
	}
}

// generateArgumentsDescription creates a description of command arguments
func generateArgumentsDescription(args []uint16) string {
	if len(args) == 0 {
		return "None"
	}

	var result strings.Builder
	for _, arg := range args {
		result.WriteString(fmt.Sprintf("• %d\n", arg))
	}
	return result.String()
}

// generateArgumentsLabel creates the appropriate label for arguments (singular/plural)
func generateArgumentsLabel(args []uint16) string {
	if len(args) == 1 {
		return "Argument:"
	}
	return "Arguments:"
}

// generateInteractiveHexDumpFromXML creates a table layout hex dump from XML script data
func generateInteractiveHexDumpFromXML(hexDump string, scriptContent string) string {
	// Parse hex dump into bytes
	hexParts := strings.Fields(hexDump)
	if len(hexParts) == 0 {
		return hexDump
	}

	var result strings.Builder
	offset := 0

	result.WriteString(`<table class="hex-table">`)
	result.WriteString(`<thead><tr><th>Hex Data</th><th>Description</th></tr></thead>`)
	result.WriteString(`<tbody>`)

	// Extract handler count from script content
	if handlerCountMatch := handlerCountPattern.FindStringSubmatch(scriptContent); len(handlerCountMatch) > 1 {
		if handlerCount, err := strconv.Atoi(handlerCountMatch[1]); err == nil && len(hexParts) >= 2 {
			// Handler count (first 2 bytes)
			result.WriteString(fmt.Sprintf(`<tr><td class="hex-header">%s %s</td><td>Handler Count: %d</td></tr>`,
				hexParts[0], hexParts[1], handlerCount))
			result.WriteString(`<tr><td class="hex-separator" colspan="2"></td></tr>`)
			offset = 2
		}
	}

	// Extract handlers and create table rows
	handlerMatches := handlerPattern.FindAllStringSubmatch(scriptContent, -1)
	for i, match := range handlerMatches {
		if len(match) >= 5 {
			// Add separator between events (except before the first one)
			if i > 0 {
				result.WriteString(`<tr><td class="hex-separator" colspan="2"></td></tr>`)
			}

			handlerContent := match[4]

			// Event header (4 bytes: event type + command count)
			if offset+3 < len(hexParts) {
				eventType, _ := strconv.ParseUint(match[2], 10, 16)
				eventName := match[3]

				result.WriteString(fmt.Sprintf(`<tr><td class="hex-event">%s %s %s %s</td><td>Event: %s (Type %d)</td></tr>`,
					hexParts[offset], hexParts[offset+1], hexParts[offset+2], hexParts[offset+3],
					eventName, eventType))
				offset += 4
			}

			// Extract commands and create table rows
			commandMatches := commandPattern.FindAllStringSubmatch(handlerContent, -1)
			for _, cmdMatch := range commandMatches {
				if len(cmdMatch) >= 5 {
					// Command header (4 bytes: command + arg count)
					if offset+3 < len(hexParts) {
						// Extract command number and generate description
						cmdNum, _ := strconv.ParseUint(cmdMatch[2], 10, 16)
						cmdDescription := generateCommandDescriptionFromNumber(uint16(cmdNum))

						result.WriteString(fmt.Sprintf(`<tr><td class="hex-command">%s %s %s %s</td><td>Command: %s</td></tr>`,
							hexParts[offset], hexParts[offset+1], hexParts[offset+2], hexParts[offset+3],
							cmdDescription))
						offset += 4
					}

					// Command arguments (2 bytes per argument)
					if argCount, err := strconv.ParseUint(cmdMatch[3], 10, 16); err == nil && argCount > 0 && offset+int(argCount)*2-1 < len(hexParts) {
						// Parse the arguments from hex
						args := make([]uint16, argCount)
						for i := uint64(0); i < argCount; i++ {
							if offset+int(i)*2+1 < len(hexParts) {
								// Convert hex string to uint16
								if val, err := strconv.ParseUint(hexParts[offset+int(i)*2]+hexParts[offset+int(i)*2+1], 16, 16); err == nil {
									args[i] = uint16(val)
								}
							}
						}

						argHex := make([]string, int(argCount)*2)
						for i := 0; i < int(argCount)*2; i++ {
							argHex[i] = hexParts[offset+i]
						}
						result.WriteString(fmt.Sprintf(`<tr><td class="hex-args">%s</td><td>%s<br>%s</td></tr>`,
							strings.Join(argHex, " "), generateArgumentsLabel(args), generateArgumentsDescription(args)))
						offset += int(argCount) * 2
					}
				}
			}
		}
	}

	// Add any remaining unparsed bytes
	if offset < len(hexParts) {
		remaining := hexParts[offset:]
		result.WriteString(fmt.Sprintf(`<tr><td class="hex-unknown">%s</td><td>Unparsed data</td></tr>`,
			strings.Join(remaining, " ")))
	}

	result.WriteString(`</tbody></table>`)
	return result.String()
}

// GenerateMainHTML generates the main iframe-based HTML file with navigation and card frames.
func (e *HTMLExporter) GenerateMainHTML(extractionDir string) error {
	// Copy cover.png to extraction directory if it exists in the project root
	// Try multiple possible locations for cover.png
	possibleCoverPaths := []string{
		"cover.png",          // Current directory
		"../cover.png",       // Parent directory
		"../../cover.png",    // Two levels up
		"../../../cover.png", // Three levels up
	}

	coverDest := filepath.Join(extractionDir, "cover.png")
	var coverSource string
	var found bool

	// Try to find cover.png in various locations
	for _, path := range possibleCoverPaths {
		if _, err := os.Stat(path); err == nil {
			coverSource = path
			found = true
			break
		}
	}

	if found {
		if _, err := os.Stat(coverDest); os.IsNotExist(err) {
			if err := utils.CopyFile(coverSource, coverDest); err != nil {
				logger.S().Warnf("Could not copy cover.png: %v", err)
			} else {
				logger.S().Debugf("Copied cover.png from %s to %s", coverSource, coverDest)
			}
		}
	}

	// Get all cards for navigation
	menu := e.GetNavigationMenu("", 0, extractionDir)

	// Create template with custom functions
	tmpl := template.New("main")
	tmpl.Funcs(template.FuncMap{
		"html": func(s string) template.HTML {
			return template.HTML(s)
		},
	})

	const mainHTMLTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Riven Card Explorer</title>
    <style>
        body {
            font-family: 'Courier New', monospace;
            line-height: 1.6;
            margin: 0;
            padding: 0;
            background-color: #1e1e1e;
            color: #d4d4d4;
            overflow: hidden;
        }

        .container {
            display: flex;
            height: 100vh;
            width: 100vw;
        }

        .navigation-sidebar {
            width: 300px;
            background-color: #2d2d2d;
            border-right: 1px solid #404040;
            padding: 20px;
            overflow-y: auto;
            height: 100vh;
            box-sizing: border-box;
        }

        .cover-section {
            position: fixed;
            top: 0;
            left: 300px;
            width: calc(100vw - 300px);
            height: 100vh;
            background-color: #1e1e1e;
            display: flex;
            align-items: center;
            justify-content: center;
            z-index: 1000;
            transition: opacity 0.3s ease;
        }

        .cover-section.hidden {
            opacity: 0;
            pointer-events: none;
        }

        .cover-image {
            max-width: 80%;
            max-height: 80%;
            object-fit: contain;
            border-radius: 8px;
            box-shadow: 0 4px 8px rgba(0, 0, 0, 0.3);
        }

        .navigation-sidebar h3 {
            color: #87CEEB;
            margin: 0 0 20px 0;
            font-size: 20px;
            font-weight: 700;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            text-align: center;
            border-bottom: 2px solid #87CEEB;
            padding-bottom: 12px;
            letter-spacing: 0.5px;
            text-shadow: 0 1px 2px rgba(0, 0, 0, 0.3);
        }

        .nav-legend {
            background-color: #252526;
            padding: 8px 10px;
            margin-bottom: 10px;
            border-radius: 4px;
            font-size: 11px;
            color: #d4d4d4;
            border-left: 3px solid #ffd700;
        }

        .nav-goto-indicator {
            color: #ffd700;
            font-weight: bold;
        }

        .nav-menu {
            display: flex;
            flex-direction: column;
            gap: 2px;
        }

        .nav-item {
            display: block;
            padding: 8px 12px;
            text-decoration: none;
            color: #d4d4d4;
            border-left: 3px solid transparent;
            border-radius: 4px;
            transition: all 0.2s ease;
            font-size: 12px;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
        }

        .nav-item:hover {
            background-color: #404040;
            color: #ffffff;
        }

        .nav-item.current {
            background-color: #404040;
            color: #ffffff;
            border-left-color: #87CEEB;
        }

        .nav-stack {
            font-weight: bold;
        }

        .nav-separator {
            margin: 0 4px;
            color: #666;
        }

        .nav-id {
            color: #87CEEB;
        }

        .nav-name {
            color: #888;
            font-size: 10px;
        }

        .card-frame {
            flex: 1;
            border: none;
            background-color: #1e1e1e;
            position: relative;
            z-index: 1;
        }

        .welcome-message {
            display: flex;
            align-items: center;
            justify-content: center;
            height: 100%;
            color: #666;
            font-size: 18px;
        }

        .filter-controls {
            background-color: #252526;
            padding: 15px;
            margin-bottom: 15px;
            border-radius: 6px;
            border-left: 3px solid #87CEEB;
        }

        .filter-controls h4 {
            color: #87CEEB;
            margin: 0 0 10px 0;
            font-size: 14px;
            font-weight: bold;
        }

        .filter-buttons {
            display: flex;
            flex-direction: column;
            gap: 5px;
        }

        .filter-btn {
            background-color: #1e1e1e;
            border: 1px solid #404040;
            color: #d4d4d4;
            padding: 6px 10px;
            border-radius: 4px;
            cursor: pointer;
            font-size: 11px;
            transition: all 0.2s ease;
            text-align: left;
        }

        .filter-btn:hover {
            background-color: #404040;
            border-color: #87CEEB;
        }

        .filter-btn.active {
            background-color: #87CEEB;
            color: #000000;
            border-color: #87CEEB;
        }

        .card-stats {
            font-size: 10px;
            color: #888;
            margin-top: 2px;
        }

        .card-stats span {
            margin-right: 8px;
        }
    </style>
</head>
<body>
    <div class="container">
        <nav class="navigation-sidebar">
            <h3>Riven Navigator</h3>
            <div class="nav-legend">
                <span class="nav-goto-indicator">* </span> = Contains "Go to Stack" commands
            </div>
            
            <div class="filter-controls">
                <h4>Sort by:</h4>
                <div class="filter-buttons">
                    <button class="filter-btn active" onclick="sortCards('default')">Default (Stack Order)</button>
                    <button class="filter-btn" onclick="sortCards('images')">Images (Desc.)</button>
                    <button class="filter-btn" onclick="sortCards('hotspots')">Hotspots (Desc.)</button>
                    <button class="filter-btn" onclick="sortCards('script')">Script Size (Desc.)</button>
                    <button class="filter-btn" onclick="sortCards('diff-min')">Diff Min (Asc.)</button>
                    <button class="filter-btn" onclick="sortCards('diff-max')">Diff Max (Desc.)</button>
                    <button class="filter-btn download-all-btn" onclick="downloadAllDiffFiles()" style="background-color: #2d5a2d; border-color: #4a7c4a; margin-top: 10px;">💾 Download All Diff Files</button>
                </div>
            </div>
            
            <div class="nav-menu" id="nav-menu">
                {{range .NavigationMenu}}
                <a href="{{.FileName}}.html" target="card" class="nav-item" style="border-left-color: {{.Color}};" title="{{if .HasGoToStack}}Contains 'Go to Stack' commands{{else}}{{.StackName}}:{{.CardID}}{{end}}" data-images="{{.ImageCount}}" data-hotspots="{{.HotspotCount}}" data-script="{{.ScriptSize}}" data-diff-min="{{.DiffMin}}" data-diff-max="{{.DiffMax}}">
                    {{if .HasGoToStack}}<span class="nav-goto-indicator">* </span>{{end}}
                    <span class="nav-stack" style="color: {{.Color}};">{{.StackName}}</span>
                    <span class="nav-separator">:</span>
                    <span class="nav-id">{{.CardID}}</span>
                    {{if .CardCode}}
                    <span class="nav-name">(0x{{printf "%08x" .CardCode}})</span>
                    {{end}}
                    <div class="card-stats">
                        <span>📷 {{.ImageCount}}</span>
                        <span>🎯 {{.HotspotCount}}</span>
                        <span>📜 {{.ScriptSize}}B</span>
                        {{if .HasComparisons}}
                        <span>🔄 {{printf "%.1f" .DiffMin}}%-{{printf "%.1f" .DiffMax}}%</span>
                        {{end}}
                    </div>
                </a>
                {{end}}
            </div>
        </nav>

        <iframe name="card" class="card-frame" src="about:blank">
            <div class="welcome-message">
                Select a card from the navigation menu to view its details
            </div>
        </iframe>
    </div>

    <div class="cover-section" id="cover-section">
        <img src="cover.png" alt="Riven Cover" class="cover-image">
    </div>

    <script>
        // Set initial welcome message and cover visibility
        document.addEventListener('DOMContentLoaded', function() {
            const iframe = document.querySelector('iframe[name="card"]');
            const coverSection = document.getElementById('cover-section');
            
            iframe.onload = function() {
                // If iframe loads about:blank, show cover image
                if (iframe.contentWindow.location.href === 'about:blank') {
                    iframe.style.display = 'none';
                    coverSection.classList.remove('hidden');
                } else {
                    // Card is loaded, hide cover and show iframe
                    iframe.style.display = 'block';
                    iframe.style.position = 'relative';
                    iframe.style.zIndex = '2';
                    coverSection.classList.add('hidden');
                }
            };
            
            // Initial state: show cover image
            iframe.style.display = 'none';
            coverSection.classList.remove('hidden');
            
            // Add click handlers to navigation items to hide cover when clicked
            const navItems = document.querySelectorAll('.nav-item');
            navItems.forEach(item => {
                item.addEventListener('click', function() {
                    coverSection.classList.add('hidden');
                    // Ensure iframe is ready to display content
                    iframe.style.display = 'block';
                    iframe.style.position = 'relative';
                    iframe.style.zIndex = '2';
                });
            });
        });

        // Sorting functionality
        function sortCards(sortType) {
            const navMenu = document.getElementById('nav-menu');
            const cards = Array.from(navMenu.children);
            
            // Update active button
            document.querySelectorAll('.filter-btn').forEach(btn => btn.classList.remove('active'));
            event.target.classList.add('active');
            
            // Sort cards based on type
            cards.sort((a, b) => {
                switch(sortType) {
                    case 'images':
                        return parseInt(b.dataset.images) - parseInt(a.dataset.images);
                    case 'hotspots':
                        return parseInt(b.dataset.hotspots) - parseInt(a.dataset.hotspots);
                    case 'script':
                        return parseInt(b.dataset.script) - parseInt(a.dataset.script);
                    case 'diff-min':
                        return parseFloat(a.dataset.diffMin) - parseFloat(b.dataset.diffMin);
                    case 'diff-max':
                        return parseFloat(b.dataset.diffMax) - parseFloat(a.dataset.diffMax);
                    case 'default':
                    default:
                        // Default sorting: maintain original order
                        return 0;
                }
            });
            
            // Re-append sorted cards
            cards.forEach(card => navMenu.appendChild(card));
        }

        // Function to download all diff files individually
        async function downloadAllDiffFiles() {
            const button = document.querySelector('.download-all-btn');
            const originalText = button.textContent;
            const mainIframe = document.querySelector('iframe[name="card"]');
            const coverSection = document.getElementById('cover-section');
            
            try {
                // Update button to show progress
                button.textContent = '⏳ Processing cards...';
                button.disabled = true;
                
                // Get all card links from the navigation menu
                const cardLinks = document.querySelectorAll('#nav-menu .nav-item');
                let totalDownloaded = 0;
                
                console.log('Found ' + cardLinks.length + ' cards to process');
                
                // Process each card
                for (let i = 0; i < cardLinks.length; i++) {
                    const link = cardLinks[i];
                    const href = link.getAttribute('href');
                    
                    // Update progress
                    button.textContent = '⏳ Processing ' + (i + 1) + '/' + cardLinks.length + '...';
                    
                    try {
                        // Extract stack name and card ID from href
                        const pathParts = href.split('/');
                        const stackName = pathParts[0];
                        const fileName = pathParts[1];
                        const cardId = fileName.replace('.html', '');
                        
                        // Load the card in the main iframe so user can see it
                        mainIframe.src = href;
                        coverSection.classList.add('hidden');
                        mainIframe.style.display = 'block';
                        
                        // Wait for the iframe to load and then extract diff files
                        const downloadedCount = await extractAndDownloadDiffFilesFromMainIframe(stackName, cardId);
                        totalDownloaded += downloadedCount;
                        
                    } catch (error) {
                        console.warn('Failed to process ' + href + ':', error);
                    }
                }
                
                // Update button to show completion
                button.textContent = '✅ Downloaded ' + totalDownloaded + ' diff files';
                setTimeout(() => {
                    button.textContent = originalText;
                    button.disabled = false;
                }, 3000);
                
            } catch (error) {
                console.error('Error downloading diff files:', error);
                alert('Error downloading diff files: ' + error.message);
                button.textContent = originalText;
                button.disabled = false;
            }
        }

        // Function to extract and download diff files from the main iframe
        async function extractAndDownloadDiffFilesFromMainIframe(stackName, cardId) {
            return new Promise((resolve, reject) => {
                const mainIframe = document.querySelector('iframe[name="card"]');
                
                // Wait for the iframe to load
                const checkIframeLoaded = () => {
                    try {
                        const cardDoc = mainIframe.contentDocument || mainIframe.contentWindow.document;
                        
                        if (cardDoc.readyState === 'complete') {
                            // Wait for the page to fully load and image comparisons to be generated
                            setTimeout(() => {
                                try {
                                    // Find all comparison results in the card
                                    const comparisonResults = cardDoc.querySelectorAll('.comparison-result');
                                    console.log('Found ' + comparisonResults.length + ' comparison results in ' + stackName + '_' + cardId);
                                    
                                    if (comparisonResults.length === 0) {
                                        // No comparisons found, try to trigger image comparison setup
                                        const setupFunction = cardDoc.defaultView.setupImageComparison;
                                        if (setupFunction) {
                                            console.log('Triggering setupImageComparison for ' + stackName + '_' + cardId);
                                            setupFunction.call(cardDoc.defaultView);
                                        }
                                        
                                        // Wait longer for comparisons to be generated
                                        setTimeout(() => {
                                            processAndDownloadComparisonResults(cardDoc, stackName, cardId, null, resolve);
                                        }, 5000); // Increased from 2000 to 5000ms
                                    } else {
                                        // Wait a bit for the canvases to be generated
                                        setTimeout(() => {
                                            processAndDownloadComparisonResults(cardDoc, stackName, cardId, null, resolve);
                                        }, 3000); // Wait 3 seconds for canvases to be generated
                                    }
                                    
                                } catch (error) {
                                    reject(error);
                                }
                            }, 2000); // Increased initial wait from 1000 to 2000ms
                        } else {
                            // Iframe not ready yet, check again in 100ms
                            setTimeout(checkIframeLoaded, 100);
                        }
                    } catch (error) {
                        reject(error);
                    }
                };
                
                // Start checking if iframe is loaded
                checkIframeLoaded();
            });
        }

        // Helper function to process comparison results and download immediately
        function processAndDownloadComparisonResults(cardDoc, stackName, cardId, iframe, resolve) {
            const comparisonResults = cardDoc.querySelectorAll('.comparison-result');
            console.log('Processing ' + comparisonResults.length + ' comparison results for ' + stackName + '_' + cardId);
            
            let processedCount = 0;
            let downloadedCount = 0;
            const totalComparisons = comparisonResults.length;
            
            if (totalComparisons === 0) {
                console.log('No comparison results found in ' + stackName + '_' + cardId);
                if (iframe) {
                    document.body.removeChild(iframe);
                }
                resolve(0);
                return;
            }
            
            comparisonResults.forEach((result, index) => {
                try {
                    // Get image information from the comparison
                    const leftImg = result.querySelector('.image-comparison-left img, .image-comparison-left canvas');
                    const rightImg = result.querySelector('.image-comparison-right img, .image-comparison-right canvas');
                    
                    if (leftImg && rightImg) {
                        // Extract image names from alt text, title, or canvas id
                        let img1Name = leftImg.alt || leftImg.title || leftImg.id || 'img1_' + index;
                        let img2Name = rightImg.alt || rightImg.title || rightImg.id || 'img2_' + index;
                        
                        // Clean up image names
                        img1Name = img1Name.replace(/^image-/, '').replace(/^image1-canvas-/, '');
                        img2Name = img2Name.replace(/^image-/, '').replace(/^image2-canvas-/, '');
                        
                        // Create filename: stack_name + card_id + img1_name + img2_name
                        const filename = (stackName + '_' + cardId + '_' + img1Name + '_vs_' + img2Name + '.png')
                            .replace(/[^a-zA-Z0-9._-]/g, '_')
                            .replace(/_+/g, '_');
                        
                        // Get the diff canvas if it exists
                        const diffCanvas = result.querySelector('.diff-canvas');
                        console.log('Looking for diff canvas in ' + stackName + '_' + cardId + ', found:', !!diffCanvas);
                        
                        if (diffCanvas) {
                            // Convert canvas to blob and download immediately
                            diffCanvas.toBlob((blob) => {
                                if (blob) {
                                    console.log('Downloading diff file: ' + filename);
                                    
                                    // Create download link and trigger download
                                    const url = URL.createObjectURL(blob);
                                    const a = document.createElement('a');
                                    a.href = url;
                                    a.download = filename;
                                    a.style.display = 'none';
                                    document.body.appendChild(a);
                                    a.click();
                                    document.body.removeChild(a);
                                    URL.revokeObjectURL(url);
                                    
                                    downloadedCount++;
                                }
                                processedCount++;
                                
                                // Check if all comparisons have been processed
                                if (processedCount === totalComparisons) {
                                    console.log('Completed processing ' + stackName + '_' + cardId + ', downloaded ' + downloadedCount + ' diff files');
                                    if (iframe) {
                                        document.body.removeChild(iframe);
                                    }
                                    resolve(downloadedCount);
                                }
                            }, 'image/png');
                        } else {
                            console.log('No diff canvas found for comparison ' + index + ' in ' + stackName + '_' + cardId);
                            processedCount++;
                            
                            // Check if all comparisons have been processed
                            if (processedCount === totalComparisons) {
                                console.log('Completed processing ' + stackName + '_' + cardId + ', downloaded ' + downloadedCount + ' diff files');
                                if (iframe) {
                                    document.body.removeChild(iframe);
                                }
                                resolve(downloadedCount);
                            }
                        }
                    } else {
                        console.log('No images found for comparison ' + index + ' in ' + stackName + '_' + cardId);
                        processedCount++;
                        
                        // Check if all comparisons have been processed
                        if (processedCount === totalComparisons) {
                            console.log('Completed processing ' + stackName + '_' + cardId + ', downloaded ' + downloadedCount + ' diff files');
                            if (iframe) {
                                document.body.removeChild(iframe);
                            }
                            resolve(downloadedCount);
                        }
                    }
                } catch (error) {
                    console.warn('Error processing comparison result:', error);
                    processedCount++;
                    
                    // Check if all comparisons have been processed
                    if (processedCount === totalComparisons) {
                        console.log('Completed processing ' + stackName + '_' + cardId + ', downloaded ' + downloadedCount + ' diff files');
                        if (iframe) {
                            document.body.removeChild(iframe);
                        }
                        resolve(downloadedCount);
                    }
                }
            });
        }
    </script>
</body>
</html>`

	// Create data structure for template
	data := struct {
		NavigationMenu []NavigationItem
	}{
		NavigationMenu: menu,
	}

	parsedTmpl, err := tmpl.Parse(mainHTMLTemplate)
	if err != nil {
		return fmt.Errorf("error parsing main HTML template: %v", err)
	}

	// Create the main HTML file
	mainHTMLFile := filepath.Join(extractionDir, "index.html")
	file, err := os.Create(mainHTMLFile)
	if err != nil {
		return fmt.Errorf("could not create main HTML file '%s': %v", mainHTMLFile, err)
	}
	defer file.Close()

	if err := parsedTmpl.Execute(file, data); err != nil {
		return fmt.Errorf("error executing main HTML template: %v", err)
	}

	logger.S().Infof("Created main navigation file: %s", mainHTMLFile)
	return nil
}

// generateCardHTML generates the complete HTML content for a card (content only, no navigation).
func (e *HTMLExporter) generateCardHTML(data *HTMLCardData) string {
	// Create template with custom functions
	tmpl := template.New("card")
	tmpl.Funcs(template.FuncMap{
		"html": func(s string) template.HTML {
			return template.HTML(s)
		},
		"subtract": func(a, b int16) int16 {
			return a - b
		},
		"shouldShowHotspots": func(imageWidth, imageHeight int) bool {
			// Only show hotspots on images that are at least the typical size (197.992 x 127.656)
			// Using slightly smaller thresholds to account for rounding
			return imageWidth >= 197 && imageHeight >= 127
		},
	})

	const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Riven Card: {{.CardName}}</title>
    <style>
        {{.CSS}}
    </style>
</head>
<body>
    <div class="main-content">
        <header>
            <h1>Riven Card: {{.CardName}}</h1>
        </header>

        <main>
        <section class="metadata">
            <h2>Metadata</h2>
            <table>
                <tr><td>Name:</td><td>{{.Metadata.Name}}</td></tr>
                <tr><td>Source Stack:</td><td>{{.Metadata.SourceStack}}</td></tr>
                <tr><td>Card ID:</td><td>{{.Metadata.ID}}</td></tr>
                <tr><td>Card Code:</td><td>{{if .Metadata.CardCode}}0x{{printf "%08x" .Metadata.CardCode}}{{else}}Not available{{end}}</td></tr>
                <tr><td>Tag:</td><td>{{.Metadata.Tag}}</td></tr>
                <tr><td>Size:</td><td>{{.Metadata.Size}} bytes</td></tr>
            </table>
        </section>

        {{if and .EmbeddedImages (gt (len .EmbeddedImages) 1)}}
        <section class="image-comparison-section">
            <h2>Image Comparisons</h2>
            <div class="image-comparison-controls">
                <div id="comparison-results" class="comparison-results">
                    <!-- Comparison results will be generated automatically by JavaScript -->
                </div>
            </div>
        </section>
        {{end}}

        {{if .EmbeddedImages}}
        <section class="images">
            <h2>Card Images ({{len .EmbeddedImages}})</h2>
            
            <div class="image-gallery">
                {{range .EmbeddedImages}}
                <div class="image-item">
                    <h3>{{.Description}}</h3>
                    <div class="image-container">
                        <img src="data:{{.MimeType}};base64,{{.Base64Data}}" alt="{{.Description}}" class="card-image" id="image-{{.Filename}}" data-width="{{.Width}}" data-height="{{.Height}}">
                        {{if shouldShowHotspots .Width .Height}}
                        <div class="hotspot-overlay" id="overlay-{{.Filename}}">
                            {{range $.Hotspots}}
                            <div class="hotspot-marker" 
                                 style="left: {{.Rectangle.Left}}px; top: {{.Rectangle.Top}}px; width: {{subtract .Rectangle.Right .Rectangle.Left}}px; height: {{subtract .Rectangle.Bottom .Rectangle.Top}}px;"
                                 title="Hotspot {{.ID}}: {{.Type}} ({{.Rectangle.Left}}, {{.Rectangle.Top}}, {{.Rectangle.Right}}, {{.Rectangle.Bottom}})">
                                <span class="hotspot-label">{{.ID}}</span>
                            </div>
                            {{end}}
                        </div>
                        {{end}}
                    </div>
                    <p class="image-filename">{{.Filename}}</p>
                    {{if shouldShowHotspots .Width .Height}}
                    <div class="hotspot-legend">
                        <h4>Hotspots on this image:</h4>
                        {{range $.Hotspots}}
                        <div class="hotspot-info">
                            <span class="hotspot-number">{{.ID}}</span>
                            <span class="hotspot-details">
                                Type: {{.Type}} | 
                                Cursor: {{.MouseCursor}} | 
                                Index: {{.Index}} | 
                                BLST: {{.BLSTID}}
                            </span>
                        </div>
                        {{end}}
                    </div>
                    {{else}}
                    <div class="hotspot-legend">
                        <h4>Image too small for hotspot display</h4>
                        <p style="color: #888; font-size: 12px; margin: 5px 0;">This image ({{.Width}}×{{.Height}}) is smaller than the typical size (197×127) and hotspots are not overlaid.</p>
                    </div>
                    {{end}}
                </div>
                {{end}}
            </div>
        </section>
        {{end}}

        {{if .Hotspots}}
        <section class="hotspots">
            <h2>Hotspots ({{len .Hotspots}})</h2>
            {{range .Hotspots}}
            <div class="hotspot">
                <h3>Hotspot {{.ID}}</h3>
                <table>
                    <tr><td>BLST ID:</td><td>{{.BLSTID}}</td></tr>
                    <tr><td>Name Record:</td><td>{{.NameRecord}}</td></tr>
                    <tr><td>Rectangle:</td><td>({{.Rectangle.Left}}, {{.Rectangle.Top}}, {{.Rectangle.Right}}, {{.Rectangle.Bottom}})</td></tr>
                    <tr><td>Mouse Cursor:</td><td>{{.MouseCursor}}</td></tr>
                    <tr><td>Index:</td><td>{{.Index}}</td></tr>
                    <tr><td>Type:</td><td>{{.Type}}</td></tr>
                    <tr><td>Script Size:</td><td>{{.ScriptSize}} bytes</td></tr>
                </table>
                
                {{if .HexDump}}
                <div class="hex-dump">
                    <h4>Script Data</h4>
                    <div class="hex-data">{{.HexDump | html}}</div>
                </div>
                {{end}}


            </div>
            {{end}}
        </section>
        {{end}}



        {{if .MainScript}}
        <section class="main-script">
            <h2>Main Script</h2>
            {{if .MainScript.HexDump}}
            <div class="hex-dump">
                <h3>Script Data</h3>
                <div class="hex-data">{{.MainScript.HexDump | html}}</div>
            </div>
            {{end}}
        </section>
        {{end}}
        </main>
    </div>

    <script>
        {{.JavaScript}}
    </script>
</body>
</html>`

	parsedTmpl, err := tmpl.Parse(htmlTemplate)
	if err != nil {
		return fmt.Sprintf("Error parsing template: %v", err)
	}

	var buf strings.Builder
	err = parsedTmpl.Execute(&buf, data)
	if err != nil {
		return fmt.Sprintf("Error executing template: %v", err)
	}

	return buf.String()
}

// getCardHTMLCSS returns the CSS styles for the card HTML (iframe content only)
func getCardHTMLCSS() template.CSS {
	return `
        body {
            font-family: 'Courier New', monospace;
            line-height: 1.6;
            margin: 0;
            padding: 20px;
            background-color: #1e1e1e;
            color: #d4d4d4;
            overflow-y: auto;
        }

        .main-content {
            max-width: 100%;
            margin: 0;
            padding: 0;
        }

        header {
            background-color: #2d2d2d;
            padding: 20px;
            border-radius: 8px;
            margin-bottom: 20px;
        }

        h1 {
            color: #87CEEB;
            margin: 0 0 10px 0;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            font-weight: 600;
        }

        h2 {
            color: #569cd6;
            border-bottom: 2px solid #569cd6;
            padding-bottom: 5px;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            font-weight: 600;
        }

        h3 {
            color: #ce9178;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            font-weight: 600;
        }

        h4 {
            color: #dcdcaa;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            font-weight: 600;
        }

        h5 {
            color: #c586c0;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            font-weight: 600;
        }

        a {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
        }

        .card-info {
            background-color: #252526;
            padding: 15px;
            border-radius: 5px;
        }

        .card-info p {
            margin: 5px 0;
        }

        section {
            background-color: #2d2d2d;
            margin: 15px 0;
            padding: 15px;
            border-radius: 8px;
        }

        .metadata {
            background-color: #252526;
            padding: 12px;
            border-radius: 6px;
            margin: 10px 0;
        }

        .metadata h2 {
            margin: 0 0 8px 0;
            font-size: 16px;
        }

        table {
            width: 100%;
            border-collapse: collapse;
            margin: 8px 0;
            font-size: 13px;
        }

        table td {
            padding: 4px 6px;
            border: 1px solid #3c3c3c;
        }

        table td:first-child {
            background-color: #252526;
            font-weight: bold;
            width: 120px;
            font-size: 12px;
        }

        .hotspots table {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            font-size: 12px;
        }

        .hotspots table td {
            padding: 4px 6px;
        }

        .hotspots table td:first-child {
            width: 120px;
        }

        .hotspot, .picture {
            background-color: #252526;
            margin: 15px 0;
            padding: 15px;
            border-radius: 5px;
            border-left: 4px solid #569cd6;
        }

        .hex-dump {
            background-color: #1e1e1e;
            padding: 15px;
            border-radius: 5px;
            margin: 10px 0;
            position: relative;
            overflow: visible;
        }

        .hex-data {
            font-family: 'Courier New', monospace;
            font-size: 12px;
            line-height: 1.4;
            color: #9cdcfe;
            background-color: #0d1117;
            padding: 10px;
            border-radius: 3px;
            overflow-x: auto;
            overflow-y: visible;
            white-space: pre-wrap;
            word-break: break-all;
            position: relative;
        }

        /* Hex table styling */
        .hex-table {
            width: 100%;
            border-collapse: collapse;
            margin: 10px 0;
            font-family: 'Courier New', monospace;
            font-size: 12px;
        }

        .hex-table th {
            background-color: #1e1e1e;
            color: #d4d4d4;
            padding: 10px;
            text-align: left;
            border: 1px solid #3c3c3c;
            font-weight: bold;
        }

        .hex-table td {
            padding: 8px 10px;
            border: 1px solid #3c3c3c;
            vertical-align: top;
        }

        .hex-table td:first-child {
            background-color: #0d1117;
            color: #9cdcfe;
            font-weight: bold;
            width: 200px;
            word-break: break-all;
        }

        .hex-table td:last-child {
            background-color: #252526;
            color: #d4d4d4;
        }

        /* Color-coded hex data types */
        .hex-header {
            background-color: #87CEEB !important;
            color: #000000 !important;
        }

        .hex-event {
            background-color: #ce9178 !important;
            color: #000000 !important;
        }

        .hex-command {
            background-color: #569cd6 !important;
            color: #ffffff !important;
        }

        .hex-args {
            background-color: #9cdcfe !important;
            color: #000000 !important;
        }

        .hex-unknown {
            background-color: #f44747 !important;
            color: #ffffff !important;
        }

        .hex-separator {
            height: 5px !important;
            background-color: #3c3c3c !important;
            border: none !important;
            padding: 0 !important;
        }

        /* Image gallery styling */
        .image-gallery {
            display: flex;
            flex-direction: column;
            gap: 20px;
            margin: 15px 0;
        }

        .image-item {
            background-color: #252526;
            padding: 15px;
            border-radius: 8px;
            border: 1px solid #3c3c3c;
            text-align: center;
        }

        .image-item h3 {
            color: #dcdcaa;
            margin: 0 0 10px 0;
            font-size: 16px;
        }

        .image-container {
            position: relative;
            display: inline-block;
        }

        .card-image {
            max-width: 100%;
            height: auto;
            border-radius: 5px;
            border: 2px solid #3c3c3c;
            box-shadow: 0 4px 8px rgba(0,0,0,0.3);
        }

        .hotspot-overlay {
            position: absolute;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            pointer-events: none;
        }

        .hotspot-marker {
            position: absolute;
            border: 2px solid #ff6b6b;
            background-color: transparent;
            border-radius: 3px;
            pointer-events: auto;
            cursor: pointer;
            transition: all 0.3s ease;
        }

        .hotspot-marker:hover {
            border-color: #ffd93d;
            background-color: transparent;
            box-shadow: 0 0 10px rgba(255, 217, 61, 0.5);
        }

        .hotspot-label {
            position: absolute;
            top: -20px;
            left: -5px;
            background-color: #ff6b6b;
            color: white;
            padding: 2px 6px;
            border-radius: 3px;
            font-size: 10px;
            font-weight: bold;
            white-space: nowrap;
        }

        .hotspot-marker:hover .hotspot-label {
            background-color: #ffd93d;
            color: #333;
        }

        .hotspot-legend {
            background-color: #252526;
            padding: 10px;
            border-radius: 5px;
            margin-top: 10px;
            border-left: 4px solid #ff6b6b;
        }

        .hotspot-legend h4 {
            color: #ff6b6b;
            margin: 0 0 10px 0;
            font-size: 14px;
        }

        .hotspot-info {
            display: flex;
            align-items: center;
            margin: 5px 0;
            padding: 5px;
            background-color: #1e1e1e;
            border-radius: 3px;
        }

        .hotspot-number {
            background-color: #ff6b6b;
            color: white;
            padding: 2px 6px;
            border-radius: 3px;
            font-size: 10px;
            font-weight: bold;
            margin-right: 10px;
            min-width: 20px;
            text-align: center;
        }

        .hotspot-details {
            color: #d4d4d4;
            font-size: 12px;
            font-family: 'Courier New', monospace;
        }

        .image-filename {
            color: #9cdcfe;
            font-family: 'Courier New', monospace;
            font-size: 12px;
            margin: 10px 0 0 0;
            opacity: 0.8;
        }

        .script {
            background-color: #1e1e1e;
            padding: 15px;
            border-radius: 5px;
            margin: 10px 0;
        }

        .handler {
            background-color: #252526;
            margin: 10px 0;
            padding: 15px;
            border-radius: 5px;
            border-left: 4px solid #ce9178;
        }

        .command {
            background-color: #1e1e1e;
            margin: 12px 0 16px 0;
            padding: 10px;
            border-radius: 3px;
            border: 1px solid #3c3c3c;
            transition: all 0.2s ease;
        }

        .command:hover {
            background-color: #2d2d2d;
            border-color: #569cd6;
        }

        .command-header {
            display: flex;
            gap: 15px;
            margin-bottom: 8px;
            font-size: 14px;
        }

        .command-id {
            color: #87CEEB;
            font-weight: bold;
        }

        .command-opcode {
            color: #dcdcaa;
        }

        .command-args {
            color: #ce9178;
        }

        .command-text {
            color: #d4d4d4;
            font-size: 14px;
            margin-bottom: 5px;
        }

        .command-hex {
            font-size: 12px;
            color: #9cdcfe;
        }

        .hex-label {
            color: #569cd6;
            font-weight: bold;
        }

        .error {
            color: #f44747;
            background-color: #2d2d2d;
            padding: 10px;
            border-radius: 3px;
            border-left: 4px solid #f44747;
        }

        .highlight {
            background-color: #264f78;
            color: #ffffff;
            padding: 2px 4px;
            border-radius: 3px;
        }

        .highlight-command {
            background-color: #87CEEB;
            color: #000000;
        }

        .highlight-args {
            background-color: #ce9178;
            color: #000000;
        }

        .highlight-hex {
            background-color: #9cdcfe;
            color: #000000;
        }

        .command-separator {
            border: none;
            height: 3px;
            background-color: #000000;
            margin: 8px 0;
            border-radius: 1px;
        }

        /* Image comparison section */
        .image-comparison-section {
            background-color: #2d2d2d;
            margin: 15px 0;
            padding: 15px;
            border-radius: 8px;
        }

        .image-comparison-section h2 {
            color: #87CEEB;
            margin: 0 0 15px 0;
            font-size: 18px;
        }

        /* Image comparison controls */
        .image-comparison-controls {
            background-color: #252526;
            padding: 20px;
            border-radius: 8px;
            margin: 0;
            border-left: 4px solid #87CEEB;
        }

        .image-comparison-controls h3 {
            color: #87CEEB;
            margin: 0 0 10px 0;
            font-size: 18px;
        }

        .image-comparison-controls p {
            color: #d4d4d4;
            margin: 0 0 15px 0;
            font-size: 14px;
        }

        .comparison-selection {
            display: flex;
            flex-direction: column;
            gap: 15px;
        }

        .selection-group {
            display: flex;
            flex-direction: column;
            gap: 8px;
        }

        .selection-group > label {
            color: #dcdcaa;
            font-weight: bold;
            font-size: 14px;
        }

        .radio-group {
            display: flex;
            flex-wrap: wrap;
            gap: 10px;
        }

        .radio-label {
            display: flex;
            align-items: center;
            gap: 6px;
            padding: 8px 12px;
            background-color: #1e1e1e;
            border: 1px solid #3c3c3c;
            border-radius: 4px;
            cursor: pointer;
            transition: all 0.2s ease;
            font-size: 12px;
        }

        .radio-label:hover {
            background-color: #2d2d2d;
            border-color: #87CEEB;
        }

        .radio-label input[type="radio"] {
            margin: 0;
            cursor: pointer;
        }

        .radio-label input[type="radio"]:checked + .radio-text {
            color: #87CEEB;
            font-weight: bold;
        }

        .radio-label:has(input[type="radio"]:checked) {
            background-color: #264f78;
            border-color: #87CEEB;
        }

        .radio-text {
            color: #d4d4d4;
            font-size: 12px;
            white-space: nowrap;
            overflow: hidden;
            text-overflow: ellipsis;
            max-width: 200px;
        }


        .comparison-results {
            display: flex;
            flex-direction: column;
            gap: 20px;
            margin-top: 20px;
        }

        .comparison-group-header {
            background-color: #252526;
            padding: 15px;
            border-radius: 6px;
            border-left: 4px solid #87CEEB;
            margin-bottom: 10px;
        }

        .comparison-group-header h3 {
            color: #87CEEB;
            margin: 0;
            font-size: 16px;
        }

        .comparison-result {
            padding: 15px;
            background-color: #1e1e1e;
            border-radius: 6px;
            border: 1px solid #3c3c3c;
        }

        .comparison-actions {
            margin-top: 15px;
            padding-top: 15px;
            border-top: 1px solid #3c3c3c;
        }

        .download-btn {
            background-color: #87CEEB;
            color: #1e1e1e;
            border: none;
            padding: 8px 16px;
            border-radius: 4px;
            cursor: pointer;
            font-size: 14px;
            font-weight: 500;
            transition: background-color 0.2s ease;
        }

        .download-btn:hover {
            background-color: #3db39d;
        }

        .download-btn:active {
            background-color: #2a9d8a;
        }

        .comparison-result h4 {
            color: #87CEEB;
            margin: 0 0 10px 0;
            font-size: 16px;
        }

        .comparison-result h5 {
            color: #dcdcaa;
            margin: 15px 0 10px 0;
            font-size: 14px;
        }

        .diff-stats {
            margin-bottom: 15px;
            padding: 10px;
            background-color: #252526;
            border-radius: 4px;
            font-family: 'Courier New', monospace;
            font-size: 12px;
            color: #d4d4d4;
        }

        .comparison-images {
            display: flex;
            gap: 20px;
            margin: 15px 0;
            justify-content: center;
            flex-wrap: wrap;
        }

        .image-comparison-left, .image-comparison-right {
            display: flex;
            flex-direction: column;
            align-items: center;
            flex: 1;
            min-width: 200px;
        }

        .comparison-canvas {
            max-width: 100%;
            height: auto;
            border: 2px solid #3c3c3c;
            border-radius: 4px;
            background-color: #000000;
            margin-bottom: 10px;
        }

        .image-name {
            color: #dcdcaa;
            font-size: 14px;
            font-weight: bold;
            text-align: center;
            padding: 5px 10px;
            background-color: #252526;
            border-radius: 4px;
            border: 1px solid #3c3c3c;
        }

        .diff-section {
            margin-top: 20px;
            text-align: center;
        }

        .diff-canvas {
            max-width: 100%;
            height: auto;
            border: 2px solid #3c3c3c;
            border-radius: 4px;
            background-color: #000000;
        }

        .size-mismatch-warning {
            color: #f44747;
            background-color: #2d2d2d;
            padding: 10px;
            border-radius: 4px;
            border-left: 4px solid #f44747;
            margin: 10px 0;
            font-size: 14px;
        }


    `
}

// getCardHTMLJavaScript returns the JavaScript for interactive features
func getCardHTMLJavaScript() template.JS {
	return `
        // Interactive features for hotspots and commands
        document.addEventListener('DOMContentLoaded', function() {
            // Add hover effects to commands
            const commands = document.querySelectorAll('.command');
            commands.forEach(function(command) {
                command.addEventListener('mouseenter', function() {
                    highlightCommand(this);
                });
                command.addEventListener('mouseleave', function() {
                    clearHighlights();
                });
            });

            // Add hotspot interaction features
            setupHotspotInteractions();
        });

        function highlightCommand(commandElement) {
            const cmd = commandElement.getAttribute('data-cmd');
            const args = commandElement.getAttribute('data-args');
            
            if (cmd) {
                commandElement.querySelector('.command-opcode').classList.add('highlight-command');
            }
            
            if (args) {
                commandElement.querySelector('.command-args').classList.add('highlight-args');
            }
        }

        function clearHighlights() {
            document.querySelectorAll('.highlight').forEach(function(el) {
                el.classList.remove('highlight-command', 'highlight-args', 'highlight-hex');
            });
        }

        function setupHotspotInteractions() {
            // Add click handlers to hotspot markers
            const hotspotMarkers = document.querySelectorAll('.hotspot-marker');
            hotspotMarkers.forEach(function(marker) {
                marker.addEventListener('click', function() {
                    const hotspotId = this.querySelector('.hotspot-label').textContent;
                    highlightHotspotInLegend(hotspotId);
                    showHotspotDetails(hotspotId);
                });

                // Add tooltip functionality
                marker.addEventListener('mouseenter', function() {
                    const title = this.getAttribute('title');
                    if (title) {
                        showTooltip(title, this);
                    }
                });

                marker.addEventListener('mouseleave', function() {
                    hideTooltip();
                });
            });

            // Add click handlers to hotspot legend items
            const hotspotInfos = document.querySelectorAll('.hotspot-info');
            hotspotInfos.forEach(function(info) {
                info.addEventListener('click', function() {
                    const hotspotId = this.querySelector('.hotspot-number').textContent;
                    highlightHotspotOnImage(hotspotId);
                });
            });
        }

        function highlightHotspotInLegend(hotspotId) {
            // Remove previous highlights
            document.querySelectorAll('.hotspot-info').forEach(function(info) {
                info.style.backgroundColor = '#1e1e1e';
            });

            // Highlight the selected hotspot
            const targetInfo = document.querySelector('.hotspot-info .hotspot-number[textContent="' + hotspotId + '"]');
            if (targetInfo) {
                targetInfo.closest('.hotspot-info').style.backgroundColor = '#264f78';
            }
        }

        function highlightHotspotOnImage(hotspotId) {
            // Remove previous highlights
            document.querySelectorAll('.hotspot-marker').forEach(function(marker) {
                marker.style.borderColor = '#ff6b6b';
                marker.style.backgroundColor = 'transparent';
            });

            // Highlight the selected hotspot
            const targetMarker = document.querySelector('.hotspot-marker .hotspot-label[textContent="' + hotspotId + '"]');
            if (targetMarker) {
                const marker = targetMarker.closest('.hotspot-marker');
                marker.style.borderColor = '#ffd93d';
                marker.style.backgroundColor = 'transparent';
                marker.style.boxShadow = '0 0 10px rgba(255, 217, 61, 0.5)';
            }
        }

        function showHotspotDetails(hotspotId) {
            // Find the hotspot details in the main hotspots section
            const hotspotSection = document.querySelector('.hotspots');
            if (hotspotSection) {
                const hotspotElements = hotspotSection.querySelectorAll('.hotspot');
                hotspotElements.forEach(function(hotspot) {
                    const title = hotspot.querySelector('h3');
                    if (title && title.textContent.includes('Hotspot ' + hotspotId)) {
                        // Scroll to the hotspot details
                        hotspot.scrollIntoView({ behavior: 'smooth', block: 'center' });
                        
                        // Add a temporary highlight
                        hotspot.style.backgroundColor = '#264f78';
                        setTimeout(function() {
                            hotspot.style.backgroundColor = '';
                        }, 2000);
                    }
                });
            }
        }

        function showTooltip(text, element) {
            // Create tooltip element
            const tooltip = document.createElement('div');
            tooltip.className = 'tooltip';
            tooltip.textContent = text;
            tooltip.style.cssText = 'position: absolute; background: #333; color: white; padding: 8px 12px; border-radius: 4px; font-size: 12px; z-index: 1000; pointer-events: none; white-space: nowrap; box-shadow: 0 2px 8px rgba(0,0,0,0.3);';

            document.body.appendChild(tooltip);

            // Position tooltip
            const rect = element.getBoundingClientRect();
            tooltip.style.left = (rect.left + rect.width / 2 - tooltip.offsetWidth / 2) + 'px';
            tooltip.style.top = (rect.top - tooltip.offsetHeight - 10) + 'px';
        }

        function hideTooltip() {
            const tooltip = document.querySelector('.tooltip');
            if (tooltip) {
                tooltip.remove();
            }
        }

        // Navigation menu enhancements
        function setupNavigationMenu() {
            const navItems = document.querySelectorAll('.nav-item');
            const navMenu = document.querySelector('.nav-menu');
            
            // Save scroll position before navigation
            navItems.forEach(function(item) {
                item.addEventListener('click', function(e) {
                    // Save the current scroll position of the navigation menu
                    if (navMenu) {
                        localStorage.setItem('navMenuScrollPosition', navMenu.scrollTop);
                    }
                    
                    // Add loading indicator
                    const loadingIndicator = document.createElement('div');
                    loadingIndicator.className = 'loading-indicator';
                    loadingIndicator.textContent = 'Loading...';
                    loadingIndicator.style.cssText = 'position: fixed; top: 50%; left: 50%; transform: translate(-50%, -50%); background: #333; color: white; padding: 20px; border-radius: 8px; z-index: 10000;';
                    document.body.appendChild(loadingIndicator);
                });
            });

            // Restore scroll position after page load
            if (navMenu) {
                const savedScrollPosition = localStorage.getItem('navMenuScrollPosition');
                if (savedScrollPosition) {
                    // Use setTimeout to ensure the DOM is fully rendered
                    setTimeout(function() {
                        navMenu.scrollTop = parseInt(savedScrollPosition);
                    }, 100);
                }
            }

            // Add search functionality to navigation
            if (navMenu) {
                const searchBox = document.createElement('input');
                searchBox.type = 'text';
                searchBox.placeholder = 'Search cards...';
                searchBox.className = 'nav-search';
                searchBox.style.cssText = 'width: 100%; padding: 8px; margin-bottom: 10px; background: #1e1e1e; border: 1px solid #404040; border-radius: 4px; color: #d4d4d4; font-size: 12px;';
                
                searchBox.addEventListener('input', function() {
                    const searchTerm = this.value.toLowerCase();
                    navItems.forEach(function(item) {
                        const text = item.textContent.toLowerCase();
                        if (text.includes(searchTerm)) {
                            item.style.display = 'flex';
                        } else {
                            item.style.display = 'none';
                        }
                    });
                });

                navMenu.parentNode.insertBefore(searchBox, navMenu);
            }
        }

        // Initialize navigation menu
        document.addEventListener('DOMContentLoaded', function() {
            setupNavigationMenu();
            setupImageComparison();
        });

        // Global variables for comparison data
        let allComparisons = [];
        let currentSortOrder = 'desc';

        // Image comparison functionality
        function setupImageComparison() {
            const comparisonResults = document.getElementById('comparison-results');
            
            if (!comparisonResults) {
                return; // Image comparison controls not present
            }

            // Get all images from the page
            const images = document.querySelectorAll('.card-image');
            if (images.length < 2) {
                return; // Need at least 2 images to compare
            }

            // Group images by dimensions
            const imageGroups = {};
            images.forEach(img => {
                const width = parseInt(img.dataset.width);
                const height = parseInt(img.dataset.height);
                const key = width + 'x' + height;
                
                if (!imageGroups[key]) {
                    imageGroups[key] = [];
                }
                imageGroups[key].push({
                    element: img,
                    width: width,
                    height: height,
                    filename: img.id.replace('image-', ''),
                    description: img.alt
                });
            });

            // Generate comparisons for each group with 2+ images
            Object.keys(imageGroups).forEach(dimensionKey => {
                const group = imageGroups[dimensionKey];
                if (group.length >= 2) {
                    generateComparisonsForGroup(group, comparisonResults);
                }
            });

            // Add sorting controls after all comparisons are generated
            if (allComparisons.length > 0) {
                addSortingControls(comparisonResults);
            }
        }

        // Generate all unique pairs for a group of images with the same dimensions
        function generateComparisonsForGroup(imageGroup, container) {
            const { width, height } = imageGroup[0];
            
            // Generate all unique pairs (order doesn't matter)
            for (let i = 0; i < imageGroup.length; i++) {
                for (let j = i + 1; j < imageGroup.length; j++) {
                    const img1 = imageGroup[i];
                    const img2 = imageGroup[j];
                    
                    // Skip comparison if images are identical (same filename or description)
                    if (img1.filename === img2.filename || img1.description === img2.description) {
                        continue;
                    }
                    
                    createComparisonResult(img1, img2, container);
                }
            }
        }

        // Create a single comparison result
        function createComparisonResult(img1, img2, container) {
            const comparisonDiv = document.createElement('div');
            comparisonDiv.className = 'comparison-result';
            
            const comparisonId = 'comparison-' + img1.filename + '-' + img2.filename;
            comparisonDiv.id = comparisonId;
            
            comparisonDiv.innerHTML = 
                '<h4>' + img1.description + ' vs ' + img2.description + '</h4>' +
                '<div class="diff-stats" id="diff-stats-' + comparisonId + '"></div>' +
                '<div class="comparison-images">' +
                    '<div class="image-comparison-left">' +
                        '<canvas id="image1-canvas-' + comparisonId + '" class="comparison-canvas"></canvas>' +
                        '<div id="image1-name-' + comparisonId + '" class="image-name">' + img1.description + '</div>' +
                    '</div>' +
                    '<div class="image-comparison-right">' +
                        '<canvas id="image2-canvas-' + comparisonId + '" class="comparison-canvas"></canvas>' +
                        '<div id="image2-name-' + comparisonId + '" class="image-name">' + img2.description + '</div>' +
                    '</div>' +
                '</div>' +
                '<div class="diff-section">' +
                    '<h5>Differences</h5>' +
                    '<canvas id="diff-canvas-' + comparisonId + '" class="diff-canvas"></canvas>' +
                '</div>' +
                '<div class="comparison-actions">' +
                    '<button class="download-btn" id="download-btn-' + comparisonId + '">Download Combined PNG</button>' +
                '</div>';
            
            container.appendChild(comparisonDiv);
            
            // Store comparison data for sorting
            const comparisonData = {
                id: comparisonId,
                element: comparisonDiv,
                img1: img1,
                img2: img2,
                diffPercentage: 0
            };
            allComparisons.push(comparisonData);
            
            // Perform the comparison
            performComparison(img1, img2, comparisonId);
        }

        // Perform comparison with side-by-side display
        function performComparison(img1, img2, comparisonId) {
            const width = img1.width;
            const height = img1.height;

            // Get canvas elements for this comparison
            const image1Canvas = document.getElementById('image1-canvas-' + comparisonId);
            const image2Canvas = document.getElementById('image2-canvas-' + comparisonId);
            const diffCanvas = document.getElementById('diff-canvas-' + comparisonId);
            const diffStats = document.getElementById('diff-stats-' + comparisonId);

                // Set up canvases
                const ctx1 = image1Canvas.getContext('2d');
                const ctx2 = image2Canvas.getContext('2d');
                const diffCtx = diffCanvas.getContext('2d');

                // Set canvas sizes
                image1Canvas.width = width;
                image1Canvas.height = height;
                image2Canvas.width = width;
                image2Canvas.height = height;
                diffCanvas.width = width;
                diffCanvas.height = height;

                // Draw images to side-by-side canvases
            ctx1.drawImage(img1.element, 0, 0);
            ctx2.drawImage(img2.element, 0, 0);

                // Get image data for comparison
                const imgData1 = ctx1.getImageData(0, 0, width, height);
                const imgData2 = ctx2.getImageData(0, 0, width, height);

                // Create diff image data
                const diffData = diffCtx.createImageData(width, height);
                let diffPixels = 0;

                // Compare pixels
                for (let i = 0; i < imgData1.data.length; i += 4) {
                    const r1 = imgData1.data[i];
                    const g1 = imgData1.data[i + 1];
                    const b1 = imgData1.data[i + 2];
                    const a1 = imgData1.data[i + 3];

                    const r2 = imgData2.data[i];
                    const g2 = imgData2.data[i + 1];
                    const b2 = imgData2.data[i + 2];
                    const a2 = imgData2.data[i + 3];

                    // Check if pixels are different
                    const threshold = 1;
                    const isDifferent = Math.abs(r1 - r2) > threshold || 
                                       Math.abs(g1 - g2) > threshold || 
                                       Math.abs(b1 - b2) > threshold || 
                                       Math.abs(a1 - a2) > threshold;

                    if (isDifferent) {
                        // Highlight difference in bright red
                        diffData.data[i] = 255;     // Red
                        diffData.data[i + 1] = 0;   // Green
                        diffData.data[i + 2] = 0;   // Blue
                        diffData.data[i + 3] = 255; // Alpha
                        diffPixels++;
                    } else {
                        // Keep original pixel (make it grayscale for better visibility)
                        const gray = Math.round(0.299 * r1 + 0.587 * g1 + 0.114 * b1);
                        diffData.data[i] = gray;     // Red
                        diffData.data[i + 1] = gray; // Green
                        diffData.data[i + 2] = gray; // Blue
                        diffData.data[i + 3] = 255;  // Alpha
                    }
                }

                // Draw the diff image
                diffCtx.putImageData(diffData, 0, 0);

                // Update stats
                const totalPixels = width * height;
                const diffPercentage = ((diffPixels / totalPixels) * 100).toFixed(2);
                
                diffStats.innerHTML = 
                    '<strong>Comparison Results:</strong><br>' +
                    'Dimensions: ' + width + ' × ' + height + '<br>' +
                    'Total pixels: ' + totalPixels.toLocaleString() + '<br>' +
                    'Different pixels: ' + diffPixels.toLocaleString() + ' (' + diffPercentage + '%)<br>';

            // Update comparison data with diff percentage
            const comparisonData = allComparisons.find(c => c.id === comparisonId);
            if (comparisonData) {
                comparisonData.diffPercentage = parseFloat(diffPercentage);
            }

            // Set up download button
            const downloadBtn = document.getElementById('download-btn-' + comparisonId);
            if (downloadBtn) {
                downloadBtn.addEventListener('click', function() {
                    downloadCombinedPNG(comparisonId, img1, img2, width, height);
                });
            }
        }

        // Download combined PNG function
        function downloadCombinedPNG(comparisonId, img1, img2, width, height) {
            // Create a new canvas for the combined image
            const combinedCanvas = document.createElement('canvas');
            const combinedCtx = combinedCanvas.getContext('2d');
            
            // Set canvas size: left image + diff + right image (3x width, 1x height)
            combinedCanvas.width = width * 3;
            combinedCanvas.height = height;
            
            // Get the individual canvases
            const image1Canvas = document.getElementById('image1-canvas-' + comparisonId);
            const image2Canvas = document.getElementById('image2-canvas-' + comparisonId);
            const diffCanvas = document.getElementById('diff-canvas-' + comparisonId);
            
            // Draw left image
            combinedCtx.drawImage(image1Canvas, 0, 0);
            
            // Draw diff image in the middle
            combinedCtx.drawImage(diffCanvas, width, 0);
            
            // Draw right image
            combinedCtx.drawImage(image2Canvas, width * 2, 0);
            
            // Convert to blob and download
            combinedCanvas.toBlob(function(blob) {
                const url = URL.createObjectURL(blob);
                const a = document.createElement('a');
                a.href = url;
                a.download = 'comparison_' + img1.filename + '_vs_' + img2.filename + '.png';
                document.body.appendChild(a);
                a.click();
                document.body.removeChild(a);
                URL.revokeObjectURL(url);
            }, 'image/png');
        }

        // Add sorting controls
        function addSortingControls(container) {
            // Calculate diff range
            const diffPercentages = allComparisons.map(c => c.diffPercentage);
            const minDiff = Math.min(...diffPercentages).toFixed(1);
            const maxDiff = Math.max(...diffPercentages).toFixed(1);
            
            // Create sorting controls
            const sortingControls = document.createElement('div');
            sortingControls.className = 'sorting-controls';
            sortingControls.style.cssText = 'margin-bottom: 20px; padding: 15px; background: #1e1e1e; border-radius: 6px; border-left: 4px solid #87CEEB;';
            
            sortingControls.innerHTML = 
                '<h3 style="color: #87CEEB; margin: 0 0 10px 0; font-size: 16px;">Comparison Controls</h3>' +
                '<div style="display: flex; align-items: center; gap: 15px; flex-wrap: wrap;">' +
                    '<span style="color: #d4d4d4;">Diff Range: <strong style="color: #87CEEB;">' + minDiff + '% - ' + maxDiff + '%</strong></span>' +
                    '<div style="display: flex; gap: 10px; align-items: center;">' +
                        '<label style="color: #d4d4d4; font-size: 14px;">Sort by diff:</label>' +
                        '<button id="sort-desc" class="sort-btn" style="padding: 5px 10px; background: #87CEEB; color: #1e1e1e; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;">High to Low</button>' +
                        '<button id="sort-asc" class="sort-btn" style="padding: 5px 10px; background: #404040; color: #d4d4d4; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;">Low to High</button>' +
                    '</div>' +
                '</div>';
            
            // Insert at the beginning of the container
            container.insertBefore(sortingControls, container.firstChild);
            
            // Add event listeners for sorting
            document.getElementById('sort-desc').addEventListener('click', function() {
                sortComparisons('desc');
                updateSortButtons('desc');
            });
            
            document.getElementById('sort-asc').addEventListener('click', function() {
                sortComparisons('asc');
                updateSortButtons('asc');
            });
        }

        // Sort comparisons by diff percentage
        function sortComparisons(order) {
            currentSortOrder = order;
            
            // Sort the comparisons array
            allComparisons.sort(function(a, b) {
                if (order === 'desc') {
                    return b.diffPercentage - a.diffPercentage;
                } else {
                    return a.diffPercentage - b.diffPercentage;
                }
            });
            
            // Reorder DOM elements
            const container = document.getElementById('comparison-results');
            const sortingControls = container.querySelector('.sorting-controls');
            
            // Remove all comparison elements (but keep sorting controls)
            allComparisons.forEach(function(comparison) {
                if (comparison.element.parentNode) {
                    comparison.element.parentNode.removeChild(comparison.element);
                }
            });
            
            // Re-insert elements in sorted order
            allComparisons.forEach(function(comparison) {
                container.appendChild(comparison.element);
            });
        }

        // Update sort button styles
        function updateSortButtons(activeOrder) {
            const descBtn = document.getElementById('sort-desc');
            const ascBtn = document.getElementById('sort-asc');
            
            if (activeOrder === 'desc') {
                descBtn.style.background = '#87CEEB';
                descBtn.style.color = '#1e1e1e';
                ascBtn.style.background = '#404040';
                ascBtn.style.color = '#d4d4d4';
            } else {
                ascBtn.style.background = '#87CEEB';
                ascBtn.style.color = '#1e1e1e';
                descBtn.style.background = '#404040';
                descBtn.style.color = '#d4d4d4';
            }
        }

    `
}

// PopulateNavigationMenuFromCARDs populates the navigation menu from all CARD files.
// This function should be called after all CARD files are generated but before HTML generation.
func (e *HTMLExporter) PopulateNavigationMenuFromCARDs(extractionDir string) {
	// Clear existing cards
	e.cardsLock.Lock()
	e.allCards = []NavigationItem{}
	e.cardsLock.Unlock()

	logger.S().Infof("Populating navigation menu from CARD files in: %s", extractionDir)

	// Walk through all directories in extraction directory
	err := filepath.WalkDir(extractionDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		// Look for CARD files
		if strings.HasSuffix(d.Name(), ".CARD") {
			// Extract stack name and card ID from filename
			// Format: 0000_00_CARD_1.CARD
			parts := strings.Split(d.Name(), "_")
			if len(parts) >= 4 && strings.HasPrefix(parts[2], "CARD") {
				cardIDStr := strings.TrimSuffix(parts[3], ".CARD")
				if cardID, err := strconv.ParseUint(cardIDStr, 10, 32); err == nil {
					// Extract stack name from directory name
					// Format: go_a_Data, go_b_Data, go_j_Data1, go_j_Data2, go_t_Data1, go_t_Data2, etc.
					dirName := filepath.Base(filepath.Dir(path))
					if strings.HasPrefix(dirName, "go_") {
						stackName := strings.TrimPrefix(dirName, "go_")
						// Handle different data directory suffixes
						stackName = strings.TrimSuffix(stackName, "_Data")
						stackName = strings.TrimSuffix(stackName, "_Data1")
						stackName = strings.TrimSuffix(stackName, "_Data2")

						// Convert stack name to proper format
						switch stackName {
						case "a":
							stackName = "main menu"
						case "b":
							stackName = "boiler island"
						case "g":
							stackName = "gehn lab"
						case "j":
							stackName = "jungle island"
						case "o":
							stackName = "observation island"
						case "p":
							stackName = "prison island"
						case "r":
							stackName = "rebel island"
						case "t":
							stackName = "temple island"
						}

						// Add to navigation menu - use filename without .CARD extension
						fileName := strings.TrimSuffix(d.Name(), ".CARD")
						e.AddCardToCollection(stackName, uint32(cardID), fmt.Sprintf("Card %d", cardID), fileName, filepath.Dir(path))
					}
				}
			}
		}

		return nil
	})

	if err != nil {
		logger.S().Warnf("Error populating navigation menu from CARD files: %v", err)
	}

	e.cardsLock.RLock()
	cardCount := len(e.allCards)
	e.cardsLock.RUnlock()
	logger.S().Infof("Navigation menu populated with %d cards from all stacks", cardCount)
}

// hasGoToStackCommand checks if a card contains "go to stack" commands
func hasGoToStackCommand(stackName string, cardID uint32) bool {
	// Check if we have any CARD files for this card that contain "go to stack" commands
	// This is a simplified approach - in a full implementation, we would parse the actual CARD files

	// First, try to find CARD files with a more flexible pattern
	patterns := []string{
		fmt.Sprintf("output/assets/*/*%d*.CARD", cardID),
		fmt.Sprintf("output/assets/*/*%d*.card", cardID),
	}

	for _, pattern := range patterns {
		cardFiles, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}

		for _, cardFile := range cardFiles {
			content, err := os.ReadFile(cardFile)
			if err != nil {
				continue
			}

			// Check if the CARD file contains Command 27
			if strings.Contains(string(content), "cmd=\"27\"") {
				return true
			}
		}
	}

	// Also check if this card is known to have inter-stack navigation
	// This could be based on a pre-computed list or database
	knownGoToStackCards := map[string]map[uint32]bool{
		"main menu": {
			1: true, // Main menu has "go to stack" commands
		},
		"boiler island": {
			107: true, // CARD 107 in boiler island has "go to stack" commands
		},
		"jungle island": {
			107: true, // CARD 107 in jungle island has "go to stack" commands
		},
		"temple island": {
			55: true, // CARD 55 in temple island has "go to stack" commands
		},
		// Additional stacks can be added here as needed.
	}

	if stackCards, exists := knownGoToStackCards[stackName]; exists {
		if hasGoToStack, exists := stackCards[cardID]; exists {
			return hasGoToStack
		}
	}

	return false
}
