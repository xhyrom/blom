# QBE targets

**QBE targets** invokes the external `qbe` executable to turn IL into assembly. It defines supported targets, chooses the host default and locates the binary through `QBE` or `PATH`.

The Blom driver uses this package between IL generation and C linking. `amd64_win` requires QBE 1.3 or newer.
