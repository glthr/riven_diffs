package constants

// GetCrossStackCardMapping returns information about cards that link between stacks.
// These represent known inter-stack jumps resolved via RMAP codes and command 27.
func GetCrossStackCardMapping() map[string][]GlobalCardMapping {
	crossStackCards := make(map[string][]GlobalCardMapping)

	// CD Version cross-stack links
	crossStackCards["cd_version"] = []GlobalCardMapping{
		{StackName: "bspit", CardID: 447, CardName: "to_office_link"},
		{StackName: "gspit", CardID: 178, CardName: "to_office_link"},
		{StackName: "jspit", CardID: 228, CardName: "to_rebel_link"},
		{StackName: "jspit", CardID: 344, CardName: "to_office_link"},
		{StackName: "ospit", CardID: 58, CardName: "to_prison_link"},
		{StackName: "ospit", CardID: 62, CardName: "to_jungle_link"},
		{StackName: "ospit", CardID: 67, CardName: "to_garden_link"},
		{StackName: "ospit", CardID: 72, CardName: "to_boiler_link"},
		{StackName: "ospit", CardID: 76, CardName: "to_temple_link"},
		{StackName: "pspit", CardID: 46, CardName: "to_office_link"},
		{StackName: "rspit", CardID: 13, CardName: "to_jungle_link"},
		{StackName: "tspit", CardID: 392, CardName: "to_office_link"},
	}

	// DVD Version cross-stack links
	crossStackCards["dvd_version"] = []GlobalCardMapping{
		{StackName: "aspit", CardID: 8, CardName: "to_office_link"},
		{StackName: "bspit", CardID: 447, CardName: "to_office_link"},
		{StackName: "gspit", CardID: 178, CardName: "to_office_link"},
		{StackName: "jspit", CardID: 228, CardName: "to_rebel_link"},
		{StackName: "jspit", CardID: 343, CardName: "to_office_link"},
		{StackName: "ospit", CardID: 58, CardName: "to_prison_link"},
		{StackName: "ospit", CardID: 62, CardName: "to_jungle_link"},
		{StackName: "ospit", CardID: 67, CardName: "to_garden_link"},
		{StackName: "ospit", CardID: 72, CardName: "to_boiler_link"},
		{StackName: "ospit", CardID: 76, CardName: "to_temple_link"},
		{StackName: "pspit", CardID: 46, CardName: "to_office_link"},
		{StackName: "rspit", CardID: 13, CardName: "to_jungle_link"},
		{StackName: "tspit", CardID: 398, CardName: "to_office_link"},
	}

	return crossStackCards
}
