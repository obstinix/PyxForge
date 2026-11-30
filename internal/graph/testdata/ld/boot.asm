global _start
_start:
    call kmain
    jmp halt
halt:
    hlt
