package constants

// GetStackInfo returns stack information by key.
func GetStackInfo(key string) *StackInfo {
	return StackRegistry[key]
}

// GetStackInfoByName returns stack information by full name.
func GetStackInfoByName(name string) *StackInfo {
	for _, info := range StackRegistry {
		if info.Name == name {
			return info
		}
	}
	return nil
}

// GetStackInfoByRNAME returns stack information by RNAME.
func GetStackInfoByRNAME(rname string) *StackInfo {
	for _, info := range StackRegistry {
		if info.RNAME == rname {
			return info
		}
	}
	return nil
}

// GetStackInfoByMHKFile returns stack information by MHK filename.
func GetStackInfoByMHKFile(filename string) *StackInfo {
	for _, info := range StackRegistry {
		for _, mhkFile := range info.MHKFiles {
			if mhkFile == filename {
				return info
			}
		}
		for _, soundFile := range info.SoundFiles {
			if soundFile == filename {
				return info
			}
		}
	}
	return nil
}
