package diffextractor

import (
	"path/filepath"
	"strings"
)

func resolveStackAndCard(htmlFile string, outputDir string, cardIndex map[string]string) (string, string, error) {
	cardBase := strings.TrimSuffix(filepath.Base(htmlFile), ".html")
	if cardPath := resolveCardPath(htmlFile, cardIndex); cardPath != "" {
		stackName, _, err := extractCardMetadata(cardPath)
		if err == nil && stackName != "" {
			return stackName, cardBase, nil
		}
	}

	relPath, err := filepath.Rel(filepath.Dir(outputDir), htmlFile)
	if err != nil {
		return "", "", err
	}
	pathParts := strings.Split(relPath, string(filepath.Separator))

	var stackName string
	if len(pathParts) >= 2 {
		stackName = getHumanReadableStackName(pathParts[0])
	} else if len(pathParts) == 1 {
		stackName = getHumanReadableStackName(filepath.Base(filepath.Dir(htmlFile)))
	}
	return stackName, cardBase, nil
}

func getHumanReadableStackName(dirName string) string {
	name := strings.TrimSuffix(dirName, "_Data")
	name = strings.TrimSuffix(name, "_Data1")
	name = strings.TrimSuffix(name, "_Data2")
	return name
}

func sanitizeStackName(stackName string) string {
	var out strings.Builder
	out.Grow(len(stackName))
	for _, r := range stackName {
		switch {
		case r >= 'a' && r <= 'z':
			out.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			out.WriteRune(r)
		case r >= '0' && r <= '9':
			out.WriteRune(r)
		case r == ' ':
			out.WriteByte('_')
		default:
			// Drop punctuation like apostrophes.
		}
	}
	return out.String()
}
