# OpenGL32.dll TEB proxy execution

a proof-of-concept demonstrating a control flow redirection technique within `opengl32.dll`. this method leverages a design quirk in how some exported functions are dispatched, providing a stealthy primitive for function hooking.

this is a "Living off the Land" technique, as it uses the intended functionality of the DLL for redirection.

## the mechanism

some functions in `opengl32.dll` do not contain logic themselves. instead, they act as simple stubs that retrieve a function pointer from a fixed offset within the current thread's Thread Environment Block (TEB) (`gs:30h`) and jump to it.

by overwriting the pointer at this specific offset in the TEB, we can redirect the program's execution flow to our own code when the function is called.

### `glPolygonOffset` disassembly

```asm
; void __stdcall glPolygonOffset(GLfloat factor, GLfloat units)
public glPolygonOffset
glPolygonOffset proc near
mov     rax, gs:30h
mov     rax, [rax+0ED8h] ; <-- Hijack target
jmp     cs:__guard_dispatch_icall_fptr
glPolygonOffset endp
```

### `glPopMatrix` disassembly

```asm
; void __stdcall glPopMatrix()
public glPopMatrix
glPopMatrix proc near
mov     rax, gs:30h
mov     rax, [rax+0E30h] ; <-- Hijack target
jmp     cs:__guard_dispatch_icall_fptr
glPopMatrix endp
```

## how the poc works

the proof-of-concept (`main.go`) demonstrates this technique:

1.  get TEB address: An assembly stub (`teb_amd64.s`) retrieves the base address of the TEB.
2.  calculate target: The address of the function pointer is calculated by adding the hardcoded offset (e.g., `0xED8` for `glPolygonOffset`) to the TEB base address.
3.  prepare payload: A `MessageBoxW` call is prepared as the payload.
4.  hook: The original function pointer at the target address is saved, and the address is overwritten with a pointer to our payload.
5.  trigger: The exported function (e.g., `glPolygonOffset`) is called, which now executes our payload.
6.  restore: The original function pointer is restored to ensure program stability.