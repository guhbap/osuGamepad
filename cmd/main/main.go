package main

import (
	"fmt"
	"log"
	"os"

	"osuGamepad/pkg/gamepad"
	"osuGamepad/pkg/wininput"
)

const (
	testMode = false
)

func main() {
	if testMode {
		if err := wininput.MoveMouse(100, 100); err != nil {
			log.Fatal("Ошибка при перемещении мыши:", err)
		}
		if err := wininput.PressKey(0x45); err != nil {
			log.Fatal("Ошибка при нажатии E:", err)
		}
		if err := wininput.PressKey(0x51); err != nil {
			log.Fatal("Ошибка при нажатии Q:", err)
		}
		return
	}
	fmt.Println("Osu! Gamepad Controller запущен")
	fmt.Println("Используйте геймпад для управления курсором в osu!")
	fmt.Println("Нажмите Start для выхода")

	// Создаем обработчик событий геймпада
	handler := gamepad.EventHandler{
		OnButtonPress:   handleButtonPress,
		OnButtonRelease: handleButtonRelease,
		OnJoystickMove:  handleJoystickMove,
	}

	// Запускаем чтение геймпада
	if err := gamepad.Start(handler, 1); err != nil {
		log.Fatal("Ошибка при запуске геймпада:", err)
	}
}

// handleButtonPress обрабатывает нажатия кнопок
func handleButtonPress(button gamepad.Button) {
	switch button {
	case gamepad.ButtonB:
		if err := wininput.DoRawClick(wininput.MOUSEEVENTF_RIGHTDOWN); err != nil {
			log.Printf("Ошибка при нажатии правой кнопки мыши: %v", err)
		}
		fmt.Println("Правый клик")

	case gamepad.ButtonA:
		// Правый клик
		if err := wininput.DoRawClick(wininput.MOUSEEVENTF_LEFTDOWN); err != nil {
			log.Printf("Ошибка при нажатии правой кнопки мыши: %v", err)
		}
		fmt.Println("Правый клик")

	case gamepad.ButtonLeftBumper:
		if err := wininput.DoRawClick(wininput.MOUSEEVENTF_RIGHTDOWN); err != nil {
			log.Printf("Ошибка при нажатии правой кнопки мыши: %v", err)
		}
		fmt.Println("Правый клик")

	case gamepad.ButtonRightBumper:
		// Правый клик
		if err := wininput.DoRawClick(wininput.MOUSEEVENTF_LEFTDOWN); err != nil {
			log.Printf("Ошибка при нажатии правой кнопки мыши: %v", err)
		}
		fmt.Println("Правый клик")

	case gamepad.ButtonStart:
		fmt.Println("Выход")
		os.Exit(0)

	default:
		fmt.Printf("Нажата кнопка: %v\n", button)
	}
}

// handleButtonRelease обрабатывает отпускания кнопок
func handleButtonRelease(button gamepad.Button) {
	switch button {
	case gamepad.ButtonB:
		if err := wininput.DoRawClick(wininput.MOUSEEVENTF_RIGHTUP); err != nil {
			log.Printf("Ошибка при отпускании левой кнопки мыши: %v", err)
		}
	case gamepad.ButtonA:
		if err := wininput.DoRawClick(wininput.MOUSEEVENTF_LEFTUP); err != nil {
			log.Printf("Ошибка при отпускании левой кнопки мыши: %v", err)
		}
	case gamepad.ButtonLeftBumper:
		if err := wininput.DoRawClick(wininput.MOUSEEVENTF_RIGHTUP); err != nil {
			log.Printf("Ошибка при отпускании левой кнопки мыши: %v", err)
		}
	case gamepad.ButtonRightBumper:
		if err := wininput.DoRawClick(wininput.MOUSEEVENTF_LEFTUP); err != nil {
			log.Printf("Ошибка при отпускании левой кнопки мыши: %v", err)
		}
	}
}

// handleJoystickMove обрабатывает движение джойстиков
func handleJoystickMove(leftX, leftY, rightX, rightY float32) {
	// Масштабируем значения джойстика для более плавного движения
	sensitivity := float32(3.0)

	deltaX := int(leftX*sensitivity + rightX*sensitivity)
	deltaY := int(leftY*sensitivity + rightY*sensitivity)

	if deltaX != 0 || deltaY != 0 {
		if err := wininput.MoveMouse(deltaX, -deltaY); err != nil {
			log.Printf("Ошибка при движении мыши: %v", err)
		}
	}
}
