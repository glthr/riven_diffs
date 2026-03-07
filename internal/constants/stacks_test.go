package constants

import (
	"testing"
)

func TestGetStackName(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected string
	}{
		{"Main menu data", "a_Data.MHK", "main menu"},
		{"Main menu sounds", "a_Sounds.MHK", "main menu"},
		{"Gehn's office data", "o_Data.MHK", "Gehn's office"},
		{"Gehn's office sounds", "o_Sounds.MHK", "Gehn's office"},
		{"Prison island data", "p_Data.MHK", "prison island"},
		{"Prison island sounds", "p_Sounds.MHK", "prison island"},
		{"Garden island data", "g_Data.MHK", "garden island"},
		{"Garden island sounds", "g_Sounds.MHK", "garden island"},
		{"Rebel age data", "r_Data.MHK", "rebel age"},
		{"Rebel age sounds", "r_Sounds.MHK", "rebel age"},
		{"Temple island data (5CD)", "t_Data.MHK", "temple island"},
		{"Temple island sounds (5CD)", "t_Sounds.MHK", "temple island"},
		{"Temple island data1 (DVD)", "t_Data1.MHK", "temple island"},
		{"Temple island data2 (DVD)", "t_Data2.MHK", "temple island"},
		{"Jungle island data (Demo)", "j_Data.MHK", "jungle island"},
		{"Jungle island sounds (Demo)", "j_Sounds.MHK", "jungle island"},
		{"Jungle island data1 (5CD/DVD)", "j_Data1.MHK", "jungle island"},
		{"Jungle island data2 (5CD/DVD)", "j_Data2.MHK", "jungle island"},
		{"Boiler island data", "b_Data.MHK", "boiler island"},
		{"Boiler island sounds", "b_Sounds.MHK", "boiler island"},
		{"Boiler island variant", "b2_data.MHK", "boiler island"},
		{"Unknown file", "unknown.MHK", ""},
		{"Empty filename", "", ""},
		{"Case sensitive", "A_DATA.MHK", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetStackName(tt.filename)
			if result != tt.expected {
				t.Errorf("GetStackName(%q) = %q, want %q", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestGetShortStackName(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected string
	}{
		{"Main menu data", "a_Data.MHK", "main menu"},
		{"Gehn's office data", "o_Data.MHK", "Gehn's office"},
		{"Prison island data", "p_Data.MHK", "prison island"},
		{"Garden island data", "g_Data.MHK", "garden island"},
		{"Rebel age data", "r_Data.MHK", "rebel age"},
		{"Temple island data", "t_Data.MHK", "temple island"},
		{"Jungle island data", "j_Data.MHK", "jungle island"},
		{"Boiler island data", "b_Data.MHK", "boiler island"},
		{"Boiler island variant", "b2_data.MHK", "boiler island"},
		{"Unknown file", "unknown.MHK", ""},
		{"Empty filename", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetShortStackName(tt.filename)
			if result != tt.expected {
				t.Errorf("GetShortStackName(%q) = %q, want %q", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestStackRegistryCompleteness(t *testing.T) {
	// Test that all stacks in the registry have valid information
	for key, info := range StackRegistry {
		t.Run("Registry_"+key, func(t *testing.T) {
			if info.Name == "" {
				t.Errorf("Stack %s has empty name", key)
			}
			if info.RNAME == "" {
				t.Errorf("Stack %s has empty RNAME", key)
			}
			if info.ShortName == "" {
				t.Errorf("Stack %s has empty short name", key)
			}
			if info.Color == "" {
				t.Errorf("Stack %s has empty color", key)
			}
			if info.Description == "" {
				t.Errorf("Stack %s has empty description", key)
			}
			if info.Order <= 0 {
				t.Errorf("Stack %s has invalid order %d", key, info.Order)
			}
			
			// Test that all MHK files are valid
			for _, mhkFile := range info.MHKFiles {
				if mhkFile == "" {
					t.Errorf("Stack %s has empty MHK file", key)
				}
			}
			
			// Test that all sound files are valid
			for _, soundFile := range info.SoundFiles {
				if soundFile == "" {
					t.Errorf("Stack %s has empty sound file", key)
				}
			}
		})
	}
}

func TestStackRegistryLookups(t *testing.T) {
	// Test GetStackInfo
	mainMenuInfo := GetStackInfo("main_menu")
	if mainMenuInfo == nil {
		t.Fatal("GetStackInfo(\"main_menu\") returned nil")
	}
	if mainMenuInfo.Name != "main menu" {
		t.Errorf("Expected main menu name to be 'main menu', got %s", mainMenuInfo.Name)
	}
	
	// Test GetStackInfoByName
	boilerInfo := GetStackInfoByName("boiler island")
	if boilerInfo == nil {
		t.Fatal("GetStackInfoByName(\"boiler island\") returned nil")
	}
	if boilerInfo.RNAME != "bspit" {
		t.Errorf("Expected boiler island RNAME to be 'bspit', got %s", boilerInfo.RNAME)
	}
	
	// Test GetStackInfoByRNAME
	jungleInfo := GetStackInfoByRNAME("jspit")
	if jungleInfo == nil {
		t.Fatal("GetStackInfoByRNAME(\"jspit\") returned nil")
	}
	if jungleInfo.Name != "jungle island" {
		t.Errorf("Expected jungle island name to be 'jungle island', got %s", jungleInfo.Name)
	}
	
	// Test GetStackInfoByMHKFile
	templeInfo := GetStackInfoByMHKFile("t_Data1.MHK")
	if templeInfo == nil {
		t.Fatal("GetStackInfoByMHKFile(\"t_Data1.MHK\") returned nil")
	}
	if templeInfo.Name != "temple island" {
		t.Errorf("Expected temple island name to be 'temple island', got %s", templeInfo.Name)
	}
	
	// Test GetMainMenuStack
	mainMenuStack := GetMainMenuStack()
	if mainMenuStack == nil {
		t.Fatal("GetMainMenuStack() returned nil")
	}
	if !mainMenuStack.IsMainMenu {
		t.Error("Main menu stack should be marked as main menu")
	}
	
	// Test GetIslandStacks
	islands := GetIslandStacks()
	if len(islands) == 0 {
		t.Fatal("GetIslandStacks() returned empty slice")
	}
	for _, island := range islands {
		if !island.IsIsland {
			t.Errorf("Island stack %s should be marked as island", island.Name)
		}
	}
	
	// Test GetAgeStacks
	ages := GetAgeStacks()
	if len(ages) == 0 {
		t.Fatal("GetAgeStacks() returned empty slice")
	}
	for _, age := range ages {
		if !age.IsAge {
			t.Errorf("Age stack %s should be marked as age", age.Name)
		}
	}
}
