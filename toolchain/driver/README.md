# Driver

**Driver** is the bridge between the compiler and the outside world. It reads a source file, generates QBE IL, invokes `qbe` and links the final executable with a C compiler. The `blom` command and end-to-end tests share it.

`std.go` locates the standard library through `BLOM_STD`, paths near the executable, or a `std` directory near the current working directory.
