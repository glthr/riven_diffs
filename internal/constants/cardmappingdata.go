package constants

// StackCardMappings defines the known card mappings for each stack.
// Based on documentation and community research.
var StackCardMappings = map[string][]GlobalCardMapping{
	"ospit": { // Gehn's office
		{StackName: "ospit", CardID: 1, CardName: "main_office"},
		{StackName: "ospit", CardID: 58, CardName: "to_prison_link"},
		{StackName: "ospit", CardID: 62, CardName: "to_jungle_link"},
		{StackName: "ospit", CardID: 67, CardName: "to_garden_link"},
		{StackName: "ospit", CardID: 72, CardName: "to_boiler_link"},
		{StackName: "ospit", CardID: 76, CardName: "to_temple_link"},
	},
	"pspit": { // Prison island
		{StackName: "pspit", CardID: 43, CardName: "to_office_link"},
		{StackName: "pspit", CardID: 46, CardName: "to_office_link"},
	},
	"rspit": { // Rebel age
		{StackName: "rspit", CardID: 3, CardName: "rebel_hub"},
		{StackName: "rspit", CardID: 13, CardName: "to_jungle_link"},
	},
	"tspit": { // Temple island
		{StackName: "tspit", CardID: 387, CardName: "to_office_link"}, // CD version
		{StackName: "tspit", CardID: 393, CardName: "to_office_link"}, // DVD version
		{StackName: "tspit", CardID: 398, CardName: "to_office_link"}, // DVD version
	},
	"bspit": { // Boiler island
		{StackName: "bspit", CardID: 444, CardName: "to_office_link"},
		{StackName: "bspit", CardID: 447, CardName: "to_office_link"},
	},
	"gspit": { // Garden island
		{StackName: "gspit", CardID: 175, CardName: "to_office_link"},
		{StackName: "gspit", CardID: 178, CardName: "to_office_link"},
	},
	"jspit": { // Jungle island
		{StackName: "jspit", CardID: 215, CardName: "rebel_area"},
		{StackName: "jspit", CardID: 228, CardName: "to_rebel_link"},
		{StackName: "jspit", CardID: 341, CardName: "to_office_link"}, // CD version
		{StackName: "jspit", CardID: 343, CardName: "to_office_link"}, // DVD version
		{StackName: "jspit", CardID: 344, CardName: "to_office_link"}, // CD version
		{StackName: "jspit", CardID: 340, CardName: "to_office_link"}, // DVD version
	},
	"aspit": { // Main menu
		{StackName: "aspit", CardID: 8, CardName: "to_office_link"}, // DVD version
		{StackName: "aspit", CardID: 9, CardName: "office_entry"},   // DVD version
	},
}

// StackIDMapping defines the stack ID numbers used in saved games.
// Based on legacy documentation.
var StackIDMapping = map[uint8]string{
	1: "ospit", // Gehn's office
	2: "pspit", // Prison island
	3: "rspit", // Rebel age
	4: "tspit", // Temple island
	5: "bspit", // Boiler island
	6: "gspit", // Garden island
	7: "jspit", // Jungle island
	8: "aspit", // Main menu
}
