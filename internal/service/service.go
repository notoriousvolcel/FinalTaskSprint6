package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert определяет формат и возвращает результат конвертации
func Convert(s string) (string, error) {

	// Обрезаем пробелы чтобы не считать их данными
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("empty input")
	}

	isMorse, err := identification(s)
	if err != nil {
		return "", err
	}

	if isMorse {
		return morse.ToText(s), nil
	}
	return morse.ToMorse(s), nil
}

// Возвращает true, если строка похожа на код Морзе.
func identification(s string) (bool, error) {

	sLower := strings.ToLower(s)

	hasLetters := strings.ContainsAny(sLower, "абвгдеёжзийклмнопрстуфхцчшщъыьэюя")

	if hasLetters {
		return false, nil
	}

	allowed := ".- "

	for _, r := range s {
		if strings.ContainsRune(allowed, r) {
			continue
		}
		return false, errors.New("unknown format")

	}

	return true, nil
}
