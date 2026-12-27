package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	ole32               = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx      = ole32.NewProc("CoInitializeEx")
	coUninitialize      = ole32.NewProc("CoUninitialize")
	coCreateInstance    = ole32.NewProc("CoCreateInstance")
	coTaskMemFree       = ole32.NewProc("CoTaskMemFree")
	user32              = syscall.NewLazyDLL("user32.dll")
	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	messageBox          = user32.NewProc("MessageBoxW")

	clsidFileOpenDialog = syscall.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	iidFileOpenDialog   = syscall.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768, Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
)

// comObject is a COM interface pointer's target. The methods are called by their place in the table.
type comObject struct{ methods *[32]uintptr }

const (
	release        = 2  // IUnknown
	dialogShow     = 3  // IModalWindow
	setOptions     = 9  // IFileDialog
	getOptions     = 10 // IFileDialog
	setTitle       = 17 // IFileDialog
	getResult      = 20 // IFileDialog
	getDisplayName = 5  // IShellItem

	pickFolders     = 0x20
	forceFileSystem = 0x40
	fileSystemPath  = 0x80058000
	cancelled       = 0x800704c7
)

// The directive keeps variables passed by address in place during the call.
//
//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) error {
	code, _, _ := syscall.SyscallN(o.methods[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return failure(code)
}

func failure(code uintptr) error {
	if uint32(code) == cancelled {
		return errCancelled
	}
	if int32(code) < 0 {
		return fmt.Errorf("folder dialog failed (%08x)", uint32(code))
	}
	return nil
}

// chooseFolder shows the Windows folder dialog on top of the app's window.
func chooseFolder() (string, error) {
	owner, _, _ := getForegroundWindow.Call()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const apartmentThreaded = 2
	code, _, _ := coInitializeEx.Call(0, apartmentThreaded)
	if err := failure(code); err != nil {
		return "", err
	}
	defer coUninitialize.Call()

	var dialog *comObject
	const inProcess = 1
	code, _, _ = coCreateInstance.Call(uintptr(unsafe.Pointer(&clsidFileOpenDialog)), 0, inProcess,
		uintptr(unsafe.Pointer(&iidFileOpenDialog)), uintptr(unsafe.Pointer(&dialog)))
	if err := failure(code); err != nil {
		return "", err
	}
	defer dialog.call(release)

	var options uint32
	if err := dialog.call(getOptions, uintptr(unsafe.Pointer(&options))); err != nil {
		return "", err
	}
	if err := dialog.call(setOptions, uintptr(options|pickFolders|forceFileSystem)); err != nil {
		return "", err
	}
	title, _ := syscall.UTF16PtrFromString("Choose the folder with your GTA 6 saves")
	dialog.call(setTitle, uintptr(unsafe.Pointer(title)))
	if err := dialog.call(dialogShow, owner); err != nil {
		return "", err
	}

	var item *comObject
	if err := dialog.call(getResult, uintptr(unsafe.Pointer(&item))); err != nil {
		return "", err
	}
	defer item.call(release)
	var name *[1 << 15]uint16
	if err := item.call(getDisplayName, fileSystemPath, uintptr(unsafe.Pointer(&name))); err != nil {
		return "", err
	}
	defer coTaskMemFree.Call(uintptr(unsafe.Pointer(name)))
	length := 0
	for length < len(name) && name[length] != 0 {
		length++
	}
	return syscall.UTF16ToString(name[:length]), nil
}

// tell shows a message and waits until it is closed.
func tell(text string) {
	words, _ := syscall.UTF16PtrFromString(text)
	title, _ := syscall.UTF16PtrFromString("GTA 6 Playtime")
	const warning, onTop = 0x30, 0x40000
	messageBox.Call(0, uintptr(unsafe.Pointer(words)), uintptr(unsafe.Pointer(title)), warning|onTop)
}
