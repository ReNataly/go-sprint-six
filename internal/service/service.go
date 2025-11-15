package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(Message string) bool {
	// Проверка пустой строки
	if strings.TrimSpace(Message) == "" {
		return false
	}
	// проверка символов: Морзе (true) или текст (false)
	for _, char := range Message {
		if !strings.ContainsRune(".- /", char) {
			return false
		}
	}
	return true
}

func ConvMessage(message string) (string, error) {

	// Проверка пустой строки
	if strings.TrimSpace(message) == "" {
		return "", fmt.Errorf("empty message")
	}

	if isMorse(message) {
		// Конвертация Морзе → Текст
		text := morse.ToText(message)
		if text == "" {
			return "", fmt.Errorf("failed to decode Morse code: %q", message) //ошибка - некорректный код Морзе
		}
		return text, nil
	} else {
		// Преобразование текста в верхний регистр
		upMessage := strings.ToUpper(message)
		// Конвертация Текст → Морзе
		morseCode := morse.ToMorse(upMessage)
		if morseCode == "" {
			return "", fmt.Errorf("failed to encode text to Morse: %q", message) //ошибка - cодержит неизвестные символы
		}
		return morseCode, nil
	}
}
