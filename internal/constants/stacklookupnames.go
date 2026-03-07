package constants

import "strings"

// GetStackName returns the stack name for a given MHK filename.
// Returns empty string if not found.
func GetStackName(filename string) string {
	if info := GetStackInfoByMHKFile(filename); info != nil {
		return info.Name
	}
	return ""
}

// GetShortStackName returns just the stack identifier (e.g., "ospit") without the description.
func GetShortStackName(filename string) string {
	stackName := GetStackName(filename)
	if stackName == "" {
		return ""
	}

	// Extract the short name before the parenthesis
	if idx := strings.Index(stackName, " ("); idx != -1 {
		return stackName[:idx]
	}
	return stackName
}

// GetShortStackNameFromFullName converts a full stack name to its short identifier.
// This is needed for card mapping lookups.
func GetShortStackNameFromFullName(fullStackName string) string {
	if info := GetStackInfoByName(fullStackName); info != nil {
		return info.RNAME
	}
	return fullStackName
}

// GetRNAMEByStackName returns the RNAME (resource name) for a given stack name.
// This is used for Command 27 inter-stack navigation.
func GetRNAMEByStackName(stackName string) string {
	if info := GetStackInfoByName(stackName); info != nil {
		return info.RNAME
	}
	return ""
}

// GetStackNameByRNAME returns the stack name for a given RNAME.
func GetStackNameByRNAME(rname string) string {
	if info := GetStackInfoByRNAME(rname); info != nil {
		return info.Name
	}
	return ""
}
