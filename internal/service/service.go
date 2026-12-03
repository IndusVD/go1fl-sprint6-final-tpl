package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(data string) (string, error) {
	if data == "" {
		return "", errors.New("Пустая строка")
	}

	text := strings.ContainsFunc(data, func(r rune) bool {
		return r != '.' && r != '-' && r != ' '
	})

	var result string
	if text {
		result = morse.ToMorse(data)
	} else {
		result = morse.ToText(data)
	}

	if result == "" {
		return "", errors.New("Не удается сконвертировать")
	}

	return result, nil
}
