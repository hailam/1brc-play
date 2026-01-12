//go:build arm64

#include "textflag.h"

// func findByte16(data *byte, delim byte) int
// Scans for delimiter byte using NEON, returns offset or -1
TEXT ·findByte16(SB), NOSPLIT, $0-24
    MOVD    data+0(FP), R0      // R0 = data pointer
    MOVBU   delim+8(FP), R1     // R1 = delimiter byte

    // Splat delimiter to all 16 lanes
    VDUP    R1, V0.B16

    // === Scan bytes 0-15 ===
    VLD1    (R0), [V1.B16]
    VCMEQ   V0.B16, V1.B16, V2.B16

    // Extract comparison results to general registers
    VMOV    V2.D[0], R2         // Low 8 bytes
    VMOV    V2.D[1], R3         // High 8 bytes

    // Check low 8 bytes first
    CBNZ    R2, found_low_0
    CBNZ    R3, found_high_0

    // === Scan bytes 16-31 ===
    ADD     $16, R0, R4
    VLD1    (R4), [V1.B16]
    VCMEQ   V0.B16, V1.B16, V2.B16
    VMOV    V2.D[0], R2
    VMOV    V2.D[1], R3
    CBNZ    R2, found_low_16
    CBNZ    R3, found_high_16

    // === Scan bytes 32-47 ===
    ADD     $32, R0, R4
    VLD1    (R4), [V1.B16]
    VCMEQ   V0.B16, V1.B16, V2.B16
    VMOV    V2.D[0], R2
    VMOV    V2.D[1], R3
    CBNZ    R2, found_low_32
    CBNZ    R3, found_high_32

    // === Scan bytes 48-63 ===
    ADD     $48, R0, R4
    VLD1    (R4), [V1.B16]
    VCMEQ   V0.B16, V1.B16, V2.B16
    VMOV    V2.D[0], R2
    VMOV    V2.D[1], R3
    CBNZ    R2, found_low_48
    CBNZ    R3, found_high_48

    // Not found in 64 bytes - fallback to scalar
    MOVD    $64, R4
scalar_loop:
    MOVBU   (R0)(R4), R5
    CMP     R1, R5
    BEQ     found_scalar
    ADD     $1, R4
    CMP     $128, R4
    BLT     scalar_loop

    // Not found
    MOVD    $-1, R0
    MOVD    R0, ret+16(FP)
    RET

found_scalar:
    MOVD    R4, ret+16(FP)
    RET

// Find position in low 8 bytes (R2 has match mask, each matching byte = 0xFF)
found_low_0:
    RBIT    R2, R2              // Reverse bits
    CLZ     R2, R2              // Count leading zeros
    LSR     $3, R2, R2          // Divide by 8 to get byte position
    MOVD    R2, ret+16(FP)
    RET

found_high_0:
    RBIT    R3, R3
    CLZ     R3, R3
    LSR     $3, R3, R3
    ADD     $8, R3
    MOVD    R3, ret+16(FP)
    RET

found_low_16:
    RBIT    R2, R2
    CLZ     R2, R2
    LSR     $3, R2, R2
    ADD     $16, R2
    MOVD    R2, ret+16(FP)
    RET

found_high_16:
    RBIT    R3, R3
    CLZ     R3, R3
    LSR     $3, R3, R3
    ADD     $24, R3
    MOVD    R3, ret+16(FP)
    RET

found_low_32:
    RBIT    R2, R2
    CLZ     R2, R2
    LSR     $3, R2, R2
    ADD     $32, R2
    MOVD    R2, ret+16(FP)
    RET

found_high_32:
    RBIT    R3, R3
    CLZ     R3, R3
    LSR     $3, R3, R3
    ADD     $40, R3
    MOVD    R3, ret+16(FP)
    RET

found_low_48:
    RBIT    R2, R2
    CLZ     R2, R2
    LSR     $3, R2, R2
    ADD     $48, R2
    MOVD    R2, ret+16(FP)
    RET

found_high_48:
    RBIT    R3, R3
    CLZ     R3, R3
    LSR     $3, R3, R3
    ADD     $56, R3
    MOVD    R3, ret+16(FP)
    RET
