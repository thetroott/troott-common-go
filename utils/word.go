package utils

import (
	"math"
	"regexp"
	"strings"

	commontypes "github.com/thetroott/troott-common-go/types"
)

func SentComp(data commontypes.SentCompDTO) commontypes.SentCompResultDTO {
	first := sentenceWords(data.Text1)
	second := sentenceWords(data.Text2)
	score := 0.0
	if data.Pattern == commontypes.SentcompInOrder && len(data.Text1) == len(data.Text2) && len(data.Text1) > 0 {
		rawScore := len(data.Text1)
		for index := 0; index < len(first) && index < len(second); index++ {
			if first[index] != second[index] {
				rawScore--
			}
		}
		score = math.Round(100 * float64(rawScore) / float64(len(data.Text1)))
	}
	if data.Pattern == commontypes.SentcompRandom && len(first) > 0 && len(second) > 0 {
		firstScore, secondScore := 0.0, 0.0
		for _, word := range second {
			if stringSliceContains(first, word) {
				firstScore++
			}
		}
		for _, word := range first {
			if stringSliceContains(second, word) {
				secondScore++
			}
		}
		firstScore = math.Round(100 * firstScore / float64(len(first)))
		secondScore = math.Round(100 * secondScore / float64(len(second)))
		score = (firstScore + secondScore) / 2
	}
	return processSentenceScore(score)
}

func sentenceWords(value string) []string {
	cleaned := regexp.MustCompile(`[^a-z ]`).ReplaceAllString(strings.ToLower(value), " ")
	return strings.Fields(cleaned)
}

func stringSliceContains(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func processSentenceScore(score float64) commontypes.SentCompResultDTO {
	result := commontypes.SentCompResultDTO{Score: score, Likely: "different"}
	switch {
	case score == 100:
		result.Likely, result.Message = "equal", "supplied strings are equal"
	case score == 0:
		result.Likely, result.Message = "not-equal", "supplied strings are not equal"
	case score > 70 && score < 100:
		result.Likely, result.Message = "mostly-equal", "supplied strings contains more equal words"
	case score > 40 && score < 70:
		result.Likely, result.Message = "less-equal", "supplied strings contains less equal words"
	case score > 0 && score < 40:
		result.Likely, result.Message = "almost-different", "supplied strings contains much less equal words"
	}
	return result
}
