import { readFileSync } from "node:fs";

import { defineConfig } from "astro/config";
import starlight from "@astrojs/starlight";

// https://astro.build/config
export default defineConfig({
  integrations: [
    starlight({
      title: "Blom",
      description:
        "Blom is a small, statically typed programming language that compiles to native code through QBE.",
      logo: {
        src: "./src/assets/logo.png",
      },
      favicon: "/favicon.png",
      social: {
        github: "https://github.com/xhyrom/blom",
      },
      lastUpdated: true,
      editLink: {
        baseUrl: "https://github.com/xhyrom/blom/tree/main/www",
      },
      customCss: ["./src/styles/index.css"],
      expressiveCode: {
        shiki: {
          langs: [
            JSON.parse(readFileSync("blom-textmate-grammar.json", "utf-8")),
          ],
        },
      },
      sidebar: [
        {
          label: "Start here",
          items: [
            { label: "Getting started", slug: "guides/getting-started" },
            { label: "Examples", slug: "guides/examples" },
          ],
        },
        {
          label: "Language",
          items: [
            { label: "Basics", slug: "language/basics" },
            { label: "Variables", slug: "language/variables" },
            { label: "Types and literals", slug: "language/types" },
            { label: "Operators", slug: "language/operators" },
            { label: "Control flow", slug: "language/control-flow" },
            { label: "Functions", slug: "language/functions" },
            { label: "Strings", slug: "language/strings" },
            { label: "Arrays and slices", slug: "language/arrays" },
            { label: "Pointers", slug: "language/pointers" },
            { label: "Deferred cleanup", slug: "language/defer" },
            { label: "Structs and methods", slug: "language/structs" },
            { label: "Generics", slug: "language/generics" },
            { label: "Interfaces", slug: "language/interfaces" },
            { label: "Enums and match", slug: "language/enums" },
            { label: "Modules and visibility", slug: "language/modules" },
            { label: "Calling C", slug: "language/calling-c" },
          ],
        },
        {
          label: "Standard library",
          items: [
            { label: "Overview", slug: "reference/std" },
            { label: "std/io", slug: "reference/std/io" },
            { label: "std/string", slug: "reference/std/string" },
            { label: "std/math", slug: "reference/std/math" },
            { label: "std/mem", slug: "reference/std/mem" },
            { label: "std/random", slug: "reference/std/random" },
            { label: "std/time", slug: "reference/std/time" },
            { label: "Option and Result", slug: "reference/std/option-result" },
            { label: "Collections and hashing", slug: "reference/std/collections" },
            { label: "std/process", slug: "reference/std/process" },
          ],
        },
        {
          label: "Reference",
          items: [{ label: "Command-line tools", slug: "reference/cli" }],
        },
      ],
    }),
  ],
});
