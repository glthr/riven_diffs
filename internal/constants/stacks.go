package constants

type StackInfo struct {
	Name        string
	RNAME       string
	ShortName   string
	MHKFiles    []string
	SoundFiles  []string
	Color       string
	Description string
	Order       int
	IsMainMenu  bool
	IsIsland    bool
	IsAge       bool
}

var StackRegistry = map[string]*StackInfo{}

func init() {
	StackRegistry["main_menu"] = &StackInfo{
		Name:        "main menu",
		RNAME:       "aspit",
		ShortName:   "main",
		MHKFiles:    []string{"a_Data.MHK"},
		SoundFiles:  []string{"a_Sounds.MHK"},
		Color:       "#4ec9b0",
		Description: "Main menu, books, and setup screens",
		Order:       1,
		IsMainMenu:  true,
	}

	StackRegistry["gehns_office"] = &StackInfo{
		Name:        "Gehn's office",
		RNAME:       "ospit",
		ShortName:   "office",
		MHKFiles:    []string{"o_Data.MHK"},
		SoundFiles:  []string{"o_Sounds.MHK"},
		Color:       "#ff8e8e",
		Description: "Gehn's office and laboratory",
		Order:       2,
	}

	StackRegistry["prison_island"] = &StackInfo{
		Name:        "prison island",
		RNAME:       "pspit",
		ShortName:   "prison",
		MHKFiles:    []string{"p_Data.MHK"},
		SoundFiles:  []string{"p_Sounds.MHK"},
		Color:       "#ff6b6b",
		Description: "Prison island with cells and guard areas",
		Order:       3,
		IsIsland:    true,
	}

	StackRegistry["garden_island"] = &StackInfo{
		Name:        "garden island",
		RNAME:       "gspit",
		ShortName:   "garden",
		MHKFiles:    []string{"g_Data.MHK"},
		SoundFiles:  []string{"g_Sounds.MHK"},
		Color:       "#51cf66",
		Description: "Garden island with lush vegetation",
		Order:       4,
		IsIsland:    true,
	}

	StackRegistry["rebel_age"] = &StackInfo{
		Name:        "rebel age",
		RNAME:       "rspit",
		ShortName:   "rebel",
		MHKFiles:    []string{"r_Data.MHK"},
		SoundFiles:  []string{"r_Sounds.MHK"},
		Color:       "#be4bdb",
		Description: "Rebel age with underground resistance",
		Order:       5,
		IsAge:       true,
	}

	StackRegistry["temple_island"] = &StackInfo{
		Name:        "temple island",
		RNAME:       "tspit",
		ShortName:   "temple",
		MHKFiles:    []string{"t_Data.MHK", "t_Data1.MHK", "t_Data2.MHK"},
		SoundFiles:  []string{"t_Sounds.MHK"},
		Color:       "#dcdcaa",
		Description: "Temple island with ancient structures",
		Order:       6,
		IsIsland:    true,
	}

	StackRegistry["jungle_island"] = &StackInfo{
		Name:        "jungle island",
		RNAME:       "jspit",
		ShortName:   "jungle",
		MHKFiles:    []string{"j_Data.MHK", "j_Data1.MHK", "j_Data2.MHK"},
		SoundFiles:  []string{"j_Sounds.MHK"},
		Color:       "#ce9178",
		Description: "Jungle island with dense vegetation",
		Order:       7,
		IsIsland:    true,
	}

	StackRegistry["boiler_island"] = &StackInfo{
		Name:        "boiler island",
		RNAME:       "bspit",
		ShortName:   "boiler",
		MHKFiles:    []string{"b_Data.MHK", "b2_data.MHK"},
		SoundFiles:  []string{"b_Sounds.MHK"},
		Color:       "#569cd6",
		Description: "Boiler island with industrial facilities",
		Order:       8,
		IsIsland:    true,
	}

	StackRegistry["extras"] = &StackInfo{
		Name:        "extras",
		RNAME:       "extras",
		ShortName:   "extras",
		MHKFiles:    []string{"Extras.MHK"},
		SoundFiles:  []string{},
		Color:       "#868e96",
		Description: "Additional content and extras",
		Order:       9,
	}
}
