package models

import "strings"

type ParsingType string

const (
	VKGroupParsingType ParsingType = "vk"
	UnknownParsingType ParsingType = "unknown"
)

func IsAvailableByParsingType(url string, parsingTypes []ParsingType) bool {
	for _, parsingType := range parsingTypes {
		if strings.Contains(url, string(parsingType)) {
			return true
		}
	}

	return false
}

func ParsingTypeByUrl(url string) ParsingType {
	urlLower := strings.ToLower(url)

	// Проверяем, содержит ли URL домен vk.com
	if strings.Contains(urlLower, "vk.com") {
		return VKGroupParsingType
	}

	if strings.Contains(urlLower, "vk.ru") {
		return VKGroupParsingType
	}

	return UnknownParsingType
}
