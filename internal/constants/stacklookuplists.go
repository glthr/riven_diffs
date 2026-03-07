package constants

// GetAllStacks returns all stacks sorted by order.
func GetAllStacks() []*StackInfo {
	var stacks []*StackInfo
	for _, info := range StackRegistry {
		stacks = append(stacks, info)
	}

	// Sort by order
	for i := 0; i < len(stacks)-1; i++ {
		for j := i + 1; j < len(stacks); j++ {
			if stacks[i].Order > stacks[j].Order {
				stacks[i], stacks[j] = stacks[j], stacks[i]
			}
		}
	}

	return stacks
}

// GetMainMenuStack returns the main menu stack info.
func GetMainMenuStack() *StackInfo {
	for _, info := range StackRegistry {
		if info.IsMainMenu {
			return info
		}
	}
	return nil
}

// GetIslandStacks returns all island stacks.
func GetIslandStacks() []*StackInfo {
	var islands []*StackInfo
	for _, info := range StackRegistry {
		if info.IsIsland {
			islands = append(islands, info)
		}
	}
	return islands
}

// GetAgeStacks returns all age stacks.
func GetAgeStacks() []*StackInfo {
	var ages []*StackInfo
	for _, info := range StackRegistry {
		if info.IsAge {
			ages = append(ages, info)
		}
	}
	return ages
}
