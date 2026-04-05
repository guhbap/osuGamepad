// Package gamepad provides a simple interface for reading gamepad input.
package gamepad

import (
	"errors"
	"fmt"
	"time"

	"github.com/harry1453/go-xinput/xinput"
)

// Button представляет кнопку геймпада
type Button int

const (
	ButtonA Button = iota
	ButtonB
	ButtonX
	ButtonY
	ButtonLeftBumper
	ButtonRightBumper
	ButtonBack
	ButtonStart
	ButtonLeftStick
	ButtonRightStick
)

// EventHandler обрабатывает события геймпада
type EventHandler struct {
	OnButtonPress   func(button Button)
	OnButtonRelease func(button Button)
	OnJoystickMove  func(leftX, leftY, rightX, rightY float32)
}

// Start начинает чтение геймпада
func Start(handler EventHandler, rate int) error {
	if xinput.LoadError != nil {
		return xinput.LoadError
	}

	controllers := xinput.GetConnectedControllers()
	if len(controllers) == 0 {
		return errors.New("no controllers connected")
	}

	fmt.Printf("Connected controllers: %v\n", controllers)

	var prevButtons map[Button]bool

	for {
		state, err := xinput.GetControllerState(xinput.Controller1)
		if err != nil {
			return err
		}

		// Обработка кнопок
		currentButtons := getButtonStates(*state)

		if handler.OnButtonPress != nil || handler.OnButtonRelease != nil {
			checkButtonsChange(prevButtons, currentButtons, handler)
		}

		prevButtons = currentButtons

		// Обработка джойстиков
		if handler.OnJoystickMove != nil {
			handler.OnJoystickMove(
				state.LeftJoystick.X,
				state.LeftJoystick.Y,
				state.RightJoystick.X,
				state.RightJoystick.Y,
			)
		}

		time.Sleep(time.Duration(rate) * time.Millisecond)
	}
}

// getButtonStates возвращает текущее состояние кнопок
func getButtonStates(state xinput.ControllerState) map[Button]bool {
	return map[Button]bool{
		ButtonA:           state.Buttons.A,
		ButtonB:           state.Buttons.B,
		ButtonX:           state.Buttons.X,
		ButtonY:           state.Buttons.Y,
		ButtonLeftBumper:  state.LeftTrigger > 0.3,
		ButtonRightBumper: state.RightTrigger > 0.3,
		ButtonBack:        state.Buttons.Back,
		ButtonStart:       state.Buttons.Start,
		ButtonLeftStick:   state.Buttons.LeftJoystick,
		ButtonRightStick:  state.Buttons.RightJoystick,
	}
}

// checkButtonsChange вызывает события при изменении состояния кнопок
func checkButtonsChange(prev, curr map[Button]bool, handler EventHandler) {
	if prev == nil {
		// При первом кадре не сравниваем
		return
	}

	for button, pressed := range curr {
		prevPressed := prev[button]

		// Нажата кнопка (было false → стало true)
		if pressed && !prevPressed && handler.OnButtonPress != nil {
			handler.OnButtonPress(button)
		}

		// Отпущена кнопка (было true → стало false)
		if !pressed && prevPressed && handler.OnButtonRelease != nil {
			handler.OnButtonRelease(button)
		}
	}
}
