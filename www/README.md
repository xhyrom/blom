# Blom documentation website

The source of the Blom documentation, built with [Astro](https://astro.build) and [Starlight](https://starlight.astro.build).

```sh
bun install
bun run dev     # local server at http://localhost:4321
bun run build   # static site in dist/
```

or, from the repository root, `moon run www:dev` / `moon run www:build`.
Run `moon run www:samples` to run the checker's regression tests, then compile every complete Blom sample and run the binaries with closed stdin.

- Pages live in `src/content/docs/` as Markdown; the sidebar is defined in `astro.config.ts`.
- `blom` code blocks are highlighted with the TextMate grammar in `blom-textmate-grammar.json`.
- Every `blom` sample should compile with the current compiler. Keep samples complete programs (with `fun @public main()`) where you can, so they can be checked by extracting them and running `blom run`. Words after `blom` on the code fence mark samples that need special handling when checking:
  - `fails`: the sample shows a compiler error and must not compile,
  - `exit=N`: the sample compiles and must exit with status `N`,
  - `nocheck`: a fragment (a declaration, an excerpt), not a program.
- `bun run build` warns about broken internal links; keep it warning-free.
