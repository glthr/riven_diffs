package navigator

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func parseImageFilename(filename string) ImageSortInfo {
	name := strings.TrimSuffix(filename, ".png")

	re := regexp.MustCompile(`^(.+?)_\d+_\d+_CARD_(\d+)_diff_(\d+)(?:_original_[12])?$`)
	matches := re.FindStringSubmatch(name)

	if len(matches) == 4 {
		stackName := matches[1]
		cardID, _ := strconv.Atoi(matches[2])
		diffID, _ := strconv.Atoi(matches[3])

		return ImageSortInfo{
			StackName: stackName,
			CardID:    cardID,
			DiffID:    diffID,
			Filename:  filename,
		}
	}

	return ImageSortInfo{
		StackName: filename,
		CardID:    0,
		DiffID:    0,
		Filename:  filename,
	}
}

func customImageSort(filenames []string) []string {
	sortInfos := make([]ImageSortInfo, len(filenames))
	for i, filename := range filenames {
		sortInfos[i] = parseImageFilename(filename)
	}

	sort.Slice(sortInfos, func(i, j int) bool {
		if sortInfos[i].StackName != sortInfos[j].StackName {
			return sortInfos[i].StackName < sortInfos[j].StackName
		}

		if sortInfos[i].CardID != sortInfos[j].CardID {
			return sortInfos[i].CardID < sortInfos[j].CardID
		}

		return sortInfos[i].DiffID < sortInfos[j].DiffID
	})

	result := make([]string, len(filenames))
	for i, info := range sortInfos {
		result[i] = info.Filename
	}

	return result
}
