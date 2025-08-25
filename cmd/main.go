package main

import (
	"fmt"
	"runtime"
	"unsafe"
	// "runtime/debug"

	wc "github.com/carved4/go-wincall"
)

type TEB struct {
	_             [0x58]byte
	TlsSlots      [64]uintptr
	_             [0x1208]byte
	TlsExpansionSlots uintptr
}

type TLS_VECTOR struct {
	Length   uint32
	Pointers [64]uintptr
}

func main() {
	if err := testGlPolygonOffsetHook(); err != nil {
		fmt.Println("glPolygonOffset hook test error:", err)
	}

	if err := testGlPopMatrixHook(); err != nil {
		fmt.Println("glPopMatrix hook test error:", err)
	}
}

func getTeb() uintptr

func testGlPopMatrixHook() error {
	wc.LoadLibraryW("opengl32.dll")
	opengl32 := wc.GetModuleBase(wc.GetHash("opengl32.dll"))
	glPopMatrixAddr := wc.GetFunctionAddress(opengl32, wc.GetHash("glPopMatrix"))
	fmt.Printf("glPopMatrix() found at: 0x%x\n", glPopMatrixAddr)
	wc.LoadLibraryW("user32.dll")
	user32 := wc.GetModuleBase(wc.GetHash("user32.dll"))
	msgBoxAddr := wc.GetFunctionAddress(user32, wc.GetHash("MessageBoxW"))
	titleUTF16, _ := wc.UTF16ptr("meowwwowo")
	msgUTF16, _ := wc.UTF16ptr("meow meow meow")
	_ = wc.SetCallbackN(uintptr(msgBoxAddr), 0, uintptr(unsafe.Pointer(msgUTF16)), uintptr(unsafe.Pointer(titleUTF16)), 0)
	payloadPtr := wc.CallbackPtr()
	tebBase := getTeb()
	fmt.Printf("TEB found at: 0x%x\n", tebBase)
	const pointerOffset = 0xE30
	targetAddr := tebBase + pointerOffset
	fmt.Printf("target address in TEB: 0x%x\n", targetAddr)
	originalFuncPtr := *(*uintptr)(unsafe.Pointer(targetAddr))
	fmt.Printf("original function pointer: 0x%x\n", originalFuncPtr)
	*(*uintptr)(unsafe.Pointer(targetAddr)) = payloadPtr
	fmt.Println("hooked function pointer.")
	fmt.Println("calling glPopMatrix()...")
	_, _ = wc.CallG0(glPopMatrixAddr)
	*(*uintptr)(unsafe.Pointer(targetAddr)) = originalFuncPtr
	fmt.Println("restored original function pointer.")
	runtime.KeepAlive(titleUTF16)
	runtime.KeepAlive(msgUTF16)

	return nil
}

func testGlPolygonOffsetHook() error {
	wc.LoadLibraryW("opengl32.dll")
	opengl32 := wc.GetModuleBase(wc.GetHash("opengl32.dll"))
	glPolygonOffsetAddr := wc.GetFunctionAddress(opengl32, wc.GetHash("glPolygonOffset"))
	fmt.Printf("glPolygonOffset() found at: 0x%x\n", glPolygonOffsetAddr)
	wc.LoadLibraryW("user32.dll")
	user32 := wc.GetModuleBase(wc.GetHash("user32.dll"))
	msgBoxAddr := wc.GetFunctionAddress(user32, wc.GetHash("MessageBoxW"))
	titleUTF16, _ := wc.UTF16ptr("yay")
	msgUTF16, _ := wc.UTF16ptr("meow meow meow")
	_ = wc.SetCallbackN(uintptr(msgBoxAddr), 0, uintptr(unsafe.Pointer(msgUTF16)), uintptr(unsafe.Pointer(titleUTF16)), 0)
	payloadPtr := wc.CallbackPtr()
	tebBase := getTeb()
	fmt.Printf("TEB found at: 0x%x\n", tebBase)
	const pointerOffset = 0xED8
	targetAddr := tebBase + pointerOffset
	fmt.Printf("target address in glDispatchTable: 0x%x\n", targetAddr)
	originalFuncPtr := *(*uintptr)(unsafe.Pointer(targetAddr))
	fmt.Printf("original function pointer: 0x%x\n", originalFuncPtr)
	*(*uintptr)(unsafe.Pointer(targetAddr)) = payloadPtr
	fmt.Println("hooked function pointer.")
	fmt.Println("calling glPolygonOffset()...")
	_, _ = wc.CallG0(glPolygonOffsetAddr)
	*(*uintptr)(unsafe.Pointer(targetAddr)) = originalFuncPtr
	fmt.Println("restored original function pointer.")

	runtime.KeepAlive(titleUTF16)
	runtime.KeepAlive(msgUTF16)

	return nil
}
