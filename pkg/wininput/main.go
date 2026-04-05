package wininput

import (
	"syscall"
	"unsafe"
)

var (
	user32        = syscall.NewLazyDLL("user32.dll")
	procSendInput = user32.NewProc("SendInput")
)

const (
	INPUT_MOUSE     = 0
	INPUT_KEYBOARD  = 1
	KEYEVENTF_KEYUP = 0x0002

	MOUSEEVENTF_MOVE            = 0x0001
	MOUSEEVENTF_LEFTDOWN        = 0x0002
	MOUSEEVENTF_LEFTUP          = 0x0004
	MOUSEEVENTF_RIGHTDOWN       = 0x0008
	MOUSEEVENTF_RIGHTUP         = 0x0010
	MOUSEEVENTF_MIDDLEDOWN      = 0x0020
	MOUSEEVENTF_MIDDLEUP        = 0x0040
	MOUSEEVENTF_XDOWN           = 0x0080
	MOUSEEVENTF_XUP             = 0x0100
	MOUSEEVENTF_WHEEL           = 0x0800
	MOUSEEVENTF_HWHEEL          = 0x1000
	MOUSEEVENTF_MOVE_NOCOALESCE = 0x2000
	MOUSEEVENTF_VIRTUALDESK     = 0x4000
	MOUSEEVENTF_ABSOLUTE        = 0x8000
)

type MouseInput struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type KeyboardInput struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type HardwareInput struct {
	UMsg    uint32
	WParamL uint16
	WParamH uint16
}

type Input struct {
	Type uint64
	Data [32]byte
}

func (in *Input) SetMouse(mi MouseInput) {
	*(*MouseInput)(unsafe.Pointer(&in.Data[0])) = mi
	in.Type = INPUT_MOUSE
}

func (in *Input) SetKeyboard(ki KeyboardInput) {
	*(*KeyboardInput)(unsafe.Pointer(&in.Data[0])) = ki
	in.Type = INPUT_KEYBOARD
}

// MoveMouse перемещает мышь на указанные координаты (относительное перемещение)
func MoveMouse(x, y int) error {
	input := Input{
		Type: INPUT_MOUSE,
	}
	input.SetMouse(MouseInput{
		Dx:      int32(x),
		Dy:      int32(y),
		DwFlags: MOUSEEVENTF_MOVE,
	})

	return sendInput([]Input{input})
}

// SetMouse устанавливает мышь в указанные координаты
func SetMouse(x, y int) error {
	input := Input{
		Type: INPUT_MOUSE,
	}
	input.SetMouse(MouseInput{
		Dx:      int32(x),
		Dy:      int32(y),
		DwFlags: MOUSEEVENTF_ABSOLUTE | MOUSEEVENTF_MOVE,
	})
	return sendInput([]Input{input})
}

func DoRawClick(button uint32) error {
	input := Input{
		Type: INPUT_MOUSE,
	}
	input.SetMouse(MouseInput{
		DwFlags: button,
	})
	return sendInput([]Input{input})
}

func DoRawKey(key uint16, flags uint32) error {
	input := Input{
		Type: INPUT_KEYBOARD,
	}
	input.SetKeyboard(KeyboardInput{
		WVk:     key,
		DwFlags: flags,
	})
	return sendInput([]Input{input})
}

// PressKey нажимает и отпускает клавишу
func PressKey(vk uint16) error {

	inputs := []Input{
		{}, {},
	}

	inputs[0].SetKeyboard(KeyboardInput{
		WVk: vk,
	})
	inputs[1].SetKeyboard(KeyboardInput{
		WVk:     vk,
		DwFlags: KEYEVENTF_KEYUP,
	})

	return sendInput(inputs)
}

// sendInput отправляет input событие в Windows
func sendInput(inputs []Input) error {
	ret, _, err := procSendInput.Call(
		uintptr(len(inputs)),
		uintptr(unsafe.Pointer(&inputs[0])),
		unsafe.Sizeof(inputs[0]),
	)
	if ret == 0 {
		return err
	}
	return nil
}
