# tree-sitter-blom

A [tree-sitter](https://tree-sitter.github.io/) 🌳 grammar for Blom, a small statically typed language that compiles to native code through QBE.

## Development

```sh
bun install
bunx tree-sitter generate   # regenerate src/ from grammar.js
bunx tree-sitter test       # run the corpus tests in test/corpus
bunx tree-sitter parse file.blom
bunx tree-sitter highlight file.blom
```

## Important Note

This repository is a [git subtree](https://www.atlassian.com/git/tutorials/git-subtree) of the [xhyrom-utils/tree-sitter-blom](https://github.com/xhyrom-utils/tree-sitter-blom)
project. Any updates made to the [xhyrom/blom](https://github.com/xhyrom/blom) repository will
automatically sync to the [xhyrom-utils/tree-sitter-blom](https://github.com/xhyrom-utils/tree-sitter-blom) repository.

If you are viewing this from the [xhyrom-utils/tree-sitter-blom](https://github.com/xhyrom-utils/tree-sitter-blom)
repository, you should not make changes here. Instead, all contributions
or modifications should be directed to the [xhyrom/blom](https://github.com/xhyrom/blom) repository.
