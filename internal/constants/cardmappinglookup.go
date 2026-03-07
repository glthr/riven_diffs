package constants

// GetStackNameByID returns the stack name for a given stack ID.
func GetStackNameByID(stackID uint8) string {
	if stackName, exists := StackIDMapping[stackID]; exists {
		return stackName
	}
	return ""
}

// GetStackIDByName returns the stack ID for a given stack name.
func GetStackIDByName(stackName string) uint8 {
	for id, name := range StackIDMapping {
		if name == stackName {
			return id
		}
	}
	return 0
}

// GetCardMapping returns card mapping information for a given stack and card ID.
func GetCardMapping(stackName string, cardID uint16) *GlobalCardMapping {
	if mappings, exists := StackCardMappings[stackName]; exists {
		for _, mapping := range mappings {
			if mapping.CardID == cardID {
				return &mapping
			}
		}
	}
	return nil
}

// GetCardMappingByCode returns card mapping information for a given card code.
func GetCardMappingByCode(cardCode uint32) *GlobalCardMapping {
	for _, mappings := range StackCardMappings {
		for _, mapping := range mappings {
			if mapping.CardCode == cardCode {
				return &mapping
			}
		}
	}
	return nil
}

// GetAllCardMappings returns all known card mappings.
func GetAllCardMappings() []GlobalCardMapping {
	var allMappings []GlobalCardMapping
	for _, mappings := range StackCardMappings {
		allMappings = append(allMappings, mappings...)
	}
	return allMappings
}
