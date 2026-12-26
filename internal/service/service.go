package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	clean := strings.TrimSpace(input)

	if clean == "" {
		return "", errors.New("invalid input")
	}

	replacer := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ")
	clean = replacer.Replace(clean)

	isMorse := strings.Trim(clean, ".- ") == ""

	var result string

	if isMorse {
		result = morse.ToText(clean)
	} else {
		result = morse.ToMorse(clean)
	}

	if result == "" {
		return "", errors.New("invalid result")
	}

	return result, nil
}
