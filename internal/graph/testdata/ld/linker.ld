/* PyxForge graph test: a small kernel's linker script. */
ENTRY(_start)
INCLUDE memory.ld
INPUT(extra.o)

SECTIONS
{
    . = 0x100000;
    .text : {
        *boot.o(.text)
        KEEP(*crt0.o(.init))
        kernel.o(.text*)
        /* old.o(.text) is commented out and links nowhere */
    }
    .data : { *missing.o(.data) }
}
