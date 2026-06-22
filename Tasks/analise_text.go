package main

import (
	"fmt"
	"sort"
	"strings"
)

func countWords(nums []string) map[string]int {
	occurrences := make(map[string]int)

	for _, num := range nums {
		occurrences[num]++
	}

	return occurrences
}

func getTopWords(wordMap map[string]int, n int) []string {
	type wordCount struct {
		word  string
		count int
	}

	pairs := make([]wordCount, 0, len(wordMap))
	for w, c := range wordMap {
		pairs = append(pairs, wordCount{w, c})
	}

	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count == pairs[j].count {
			return pairs[i].word < pairs[j].word
		}
		return pairs[i].count > pairs[j].count
	})

	limit := n
	if limit > len(pairs) {
		limit = len(pairs)
	}
	result := make([]string, limit)
	for i := 0; i < limit; i++ {
		result[i] = pairs[i].word
	}
	return result
}

func AnalyzeText(text string) {
	ltext := strings.ToLower(text)
	textWithoutDots := strings.ReplaceAll(ltext, ",", "")
	textWithoutDots = strings.ReplaceAll(textWithoutDots, ".", "")
	textWithoutDots = strings.ReplaceAll(textWithoutDots, "!", "")
	textWithoutDots = strings.ReplaceAll(textWithoutDots, "?", "")

	splitText := strings.Split(textWithoutDots, " ")

	words := countWords(splitText)
	maxC := 0
	var maxW string
	for w, c := range words {
		if maxC < c {
			maxC = c
			maxW = w
		}
	}
	top := getTopWords(words, 5)

	fmt.Printf("Количество слов: %d\n", len(splitText))
	fmt.Printf("Количество уникальных слов: %d\n", len(words))
	fmt.Printf("Самое часто встречающееся слово: \"%s\" (встречается %d раз)\n", maxW, maxC)
	fmt.Println("Топ-5 самых часто встречающихся слов:")
	for _, word := range top {
		fmt.Printf("\"%s\": %d раз\n", word, words[word])
	}
}
