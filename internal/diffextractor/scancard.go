package diffextractor

import (
	"os"
	"path/filepath"
	"strings"

	"mhk_extractor/internal/patterns"
)

func extractImageNamesFromCard(cardPath string) ([]string, error) {
	content, err := os.ReadFile(cardPath)
	if err != nil {
		return nil, err
	}
	matches := patterns.Image.FindAllStringSubmatch(string(content), -1)
	if len(matches) == 0 {
		return nil, nil
	}
	seen := make(map[string]struct{})
	var names []string
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		name := strings.TrimSpace(match[1])
		if name == "" {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(name), ".png") {
			name += ".png"
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names, nil
}

func resolveCardPath(htmlFile string, cardIndex map[string]string) string {
	if cardIndex == nil {
		return ""
	}
	cardName := strings.TrimSuffix(filepath.Base(htmlFile), ".html") + ".CARD"
	return cardIndex[cardName]
}

func extractCardMetadata(cardPath string) (string, string, error) {
	content, err := os.ReadFile(cardPath)
	if err != nil {
		return "", "", err
	}
	stackName := ""
	if match := patterns.SourceStack.FindStringSubmatch(string(content)); len(match) > 1 {
		stackName = strings.TrimSpace(match[1])
	}
	cardID := ""
	if match := patterns.ID.FindStringSubmatch(string(content)); len(match) > 1 {
		cardID = strings.TrimSpace(match[1])
	}
	if stackName != "" {
		stackName = sanitizeStackName(stackName)
	}
	return stackName, cardID, nil
}
