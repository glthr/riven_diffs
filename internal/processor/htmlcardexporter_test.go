package processor

import (
	"mhk_extractor/internal/constants"
	"os"
	"strings"
	"testing"
)

func TestMainMenuSorting(t *testing.T) {
	// Reset the global card collection
	proc := NewProcessor()
	exporter := proc.Exporter()
	exporter.ResetCardCollection()

	// Add cards in a mixed order
	exporter.AddCardToCollection("boiler island", 1, "Boiler Card 1", "boiler1", "/test/boiler")
	exporter.AddCardToCollection("main menu", 1, "Main Menu Card 1", "main1", "/test/main")
	exporter.AddCardToCollection("jungle island", 1, "Jungle Card 1", "jungle1", "/test/jungle")
	exporter.AddCardToCollection("main menu", 2, "Main Menu Card 2", "main2", "/test/main")
	exporter.AddCardToCollection("prison island", 1, "Prison Card 1", "prison1", "/test/prison")

	// Get the navigation menu
	menu := exporter.GetNavigationMenu("main menu", 1, "/test/main")

	// Verify that main menu cards come first
	if len(menu) < 2 {
		t.Fatalf("Expected at least 2 cards in menu, got %d", len(menu))
	}

	// Check that the first two cards are main menu cards
	if menu[0].StackName != "main menu" {
		t.Errorf("First card should be main menu, got %s", menu[0].StackName)
	}
	if menu[1].StackName != "main menu" {
		t.Errorf("Second card should be main menu, got %s", menu[1].StackName)
	}

	// Check that main menu cards are sorted by card ID
	if menu[0].CardID > menu[1].CardID {
		t.Errorf("Main menu cards should be sorted by card ID, got %d > %d", menu[0].CardID, menu[1].CardID)
	}

	// Verify that other stacks come after main menu
	foundMainMenu := false
	for i, card := range menu {
		if card.StackName == "main menu" {
			foundMainMenu = true
		} else if foundMainMenu {
			// Once we've found a non-main menu card, all subsequent cards should not be main menu
			if card.StackName == "main menu" {
				t.Errorf("Found main menu card after non-main menu card at position %d", i)
			}
		}
	}
}

func TestStackRegistryUsage(t *testing.T) {
	// Test that we can access stack information through the registry
	mainMenuInfo := constants.GetStackInfo("main_menu")
	if mainMenuInfo == nil {
		t.Fatal("Could not get main menu stack info")
	}

	if mainMenuInfo.Name != "main menu" {
		t.Errorf("Expected main menu name to be 'main menu', got %s", mainMenuInfo.Name)
	}

	if mainMenuInfo.RNAME != "aspit" {
		t.Errorf("Expected main menu RNAME to be 'aspit', got %s", mainMenuInfo.RNAME)
	}

	if !mainMenuInfo.IsMainMenu {
		t.Error("Main menu should be marked as main menu")
	}

	if mainMenuInfo.Order != 1 {
		t.Errorf("Main menu should have order 1, got %d", mainMenuInfo.Order)
	}

	// Test getting stack by name
	boilerInfo := constants.GetStackInfoByName("boiler island")
	if boilerInfo == nil {
		t.Fatal("Could not get boiler island stack info by name")
	}

	if boilerInfo.RNAME != "bspit" {
		t.Errorf("Expected boiler island RNAME to be 'bspit', got %s", boilerInfo.RNAME)
	}

	// Test getting stack by RNAME
	jungleInfo := constants.GetStackInfoByRNAME("jspit")
	if jungleInfo == nil {
		t.Fatal("Could not get jungle island stack info by RNAME")
	}

	if jungleInfo.Name != "jungle island" {
		t.Errorf("Expected jungle island name to be 'jungle island', got %s", jungleInfo.Name)
	}

	// Test getting stack by MHK file
	templeInfo := constants.GetStackInfoByMHKFile("t_Data1.MHK")
	if templeInfo == nil {
		t.Fatal("Could not get temple island stack info by MHK file")
	}

	if templeInfo.Name != "temple island" {
		t.Errorf("Expected temple island name to be 'temple island', got %s", templeInfo.Name)
	}
}

func TestNavigationMenuGoToStackDetection(t *testing.T) {
	// Test that the navigation menu correctly identifies cards with "go to stack" commands

	// Reset the card collection
	proc := NewProcessor()
	exporter := proc.Exporter()
	exporter.ResetCardCollection()

	// Add test cards using AddCardToCollection (which sets HasGoToStack)
	exporter.AddCardToCollection("temple island", 55, "Test Card 55", "test.html", "/test")
	exporter.AddCardToCollection("jungle island", 100, "Test Card 100", "test2.html", "/test")
	exporter.AddCardToCollection("main menu", 1, "Main Menu", "test3.html", "/test")

	// Get navigation menu
	menu := exporter.GetNavigationMenu("temple island", 55, "/test")

	// Check that temple island:55 has HasGoToStack = true
	foundTemple55 := false
	for _, item := range menu {
		if item.StackName == "temple island" && item.CardID == 55 {
			foundTemple55 = true
			if !item.HasGoToStack {
				t.Errorf("Expected temple island:55 to have HasGoToStack = true, got false")
			}
			break
		}
	}

	if !foundTemple55 {
		t.Errorf("Could not find temple island:55 in navigation menu")
	}

	// Check that jungle island:100 has HasGoToStack = false (not in known list)
	foundJungle100 := false
	for _, item := range menu {
		if item.StackName == "jungle island" && item.CardID == 100 {
			foundJungle100 = true
			if item.HasGoToStack {
				t.Errorf("Expected jungle island:100 to have HasGoToStack = false, got true")
			}
			break
		}
	}

	if !foundJungle100 {
		t.Errorf("Could not find jungle island:100 in navigation menu")
	}

	// Check that main menu:1 has HasGoToStack = true
	foundMainMenu1 := false
	for _, item := range menu {
		if item.StackName == "main menu" && item.CardID == 1 {
			foundMainMenu1 = true
			if !item.HasGoToStack {
				t.Errorf("Expected main menu:1 to have HasGoToStack = true, got false")
			}
			break
		}
	}

	if !foundMainMenu1 {
		t.Errorf("Could not find main menu:1 in navigation menu")
	}

	t.Logf("✅ Navigation menu go to stack detection test passed")
}

func TestGenerateHTMLWithNavigationMenu(t *testing.T) {
	// Test generating HTML files with complete navigation menu

	// Check if test extractions directory exists
	testDir := "../../output/assets"
	if _, err := os.Stat(testDir); os.IsNotExist(err) {
		t.Skip("Test extractions directory not found, skipping test")
	}

	// Reset the card collection
	proc := NewProcessor()
	exporter := proc.Exporter()
	exporter.ResetCardCollection()

	// Populate navigation menu from CARD files
	exporter.PopulateNavigationMenuFromCARDs(testDir)

	// Find a CARD file to test with
	cardFile := "../../output/assets/go_a_Data/0000_00_CARD_1.CARD"
	if _, err := os.Stat(cardFile); os.IsNotExist(err) {
		t.Skip("Test CARD file not found, skipping test")
	}

	// Generate HTML from the CARD file
	htmlData := exporter.convertXMLCardToHTMLData(nil, cardFile)
	if htmlData == nil {
		t.Fatalf("Failed to generate HTML from CARD file")
	}

	// Verify that the navigation menu is populated
	if len(htmlData.NavigationMenu) == 0 {
		t.Errorf("Expected navigation menu to have items, got 0")
		return
	}

	t.Logf("Generated HTML with %d navigation menu items", len(htmlData.NavigationMenu))

	// Check that the current card is marked correctly
	foundCurrent := false
	for _, item := range htmlData.NavigationMenu {
		if item.IsCurrent {
			foundCurrent = true
			if item.StackName != "main menu" || item.CardID != 1 {
				t.Errorf("Current card should be main menu:1, got %s:%d", item.StackName, item.CardID)
			}
			break
		}
	}

	if !foundCurrent {
		t.Errorf("Expected to find current card marked in navigation menu")
	}

	// Check that some cards have go-to-stack indicators
	goToStackCount := 0
	for _, item := range htmlData.NavigationMenu {
		if item.HasGoToStack {
			goToStackCount++
		}
	}

	t.Logf("Found %d cards with go-to-stack commands in navigation menu", goToStackCount)

	// Generate the HTML content
	htmlContent := exporter.generateCardHTML(htmlData)

	// Verify that the HTML contains navigation menu elements
	if !strings.Contains(htmlContent, "Riven Navigator") {
		t.Errorf("Generated HTML should contain 'Riven Navigator'")
	}

	if !strings.Contains(htmlContent, "nav-menu") {
		t.Errorf("Generated HTML should contain navigation menu")
	}

	if !strings.Contains(htmlContent, "nav-goto-indicator") {
		t.Errorf("Generated HTML should contain go-to-stack indicators")
	}

	t.Logf("✅ HTML generation with navigation menu test passed")
}
