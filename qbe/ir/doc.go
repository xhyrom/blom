// Package ir models the QBE intermediate language (IL) as described in
// https://c9x.me/compile/doc/il.html (QBE 1.2) and renders it as text that
// the qbe binary accepts.
//
// The model is split into:
//
//   - types: [Basic] and user-defined [Aggregate] types;
//   - values: [Temp], [Global], [Int], [Float32] and [Float64];
//   - instructions: types implementing [Instr], grouped into [Statement]s;
//   - control flow: [Block]s ending in a [Terminator];
//   - definitions: [Function], [Data] and [Aggregate], collected in a [Module].
//
// A [Builder] helps generating function bodies: it hands out unique
// temporaries and labels and keeps the emitted IL well formed (for example by
// opening a fresh unreachable block when code is emitted after a terminator).
//
// The String methods render IL. Structural misuse that would produce IL
// rejected by qbe (an invalid type for an instruction, an alignment that is
// not supported, a non-finite float with no textual form, ...) is reported by
// panicking, as it is always a bug in the code generating the IL.
package ir
