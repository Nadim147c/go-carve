package carve

import "strings"

func toPascalCase(input string) string {
	words := strings.Split(input, "_")

	var builder strings.Builder

	for _, word := range words {
		if word == "" {
			continue // Skip extra underscores like "some__name"
		}
		firstChar := strings.ToUpper(string(word[0]))
		restOfWord := strings.ToLower(word[1:])
		builder.WriteString(firstChar)
		builder.WriteString(restOfWord)
	}

	return builder.String()
}

func toPascalCases(inputs []string) []string {
	out := make([]string, len(inputs))
	for i := range len(inputs) {
		out[i] = toPascalCase(inputs[i])
	}
	return out
}
