#include "textflag.h"
#include "go_asm.h"

TEXT ·getTeb(SB), NOSPLIT, $0-8
    // TEB is at GS:0x30 on x64 Windows
    MOVQ 0x30(GS), AX
    MOVQ AX, ret+0(FP)
    RET
