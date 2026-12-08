# Blokový `defer` pre Blom

## Zámer

Blom je staticky typovaný jazyk bez GC, ktorý kompiluje priamo do QBE. `defer` má zjednodušiť cleanup a podobné akcie tým, že ich zápis bude vedľa získania zdroja, ale vykonajú sa pri opustení lexikálneho bloku. Používateľ zvolil blokový variant s jedným volaním alebo blokom namiesto funkcie viazanej sémantiky z Go.

## Ciele

- Pridať kľúčové slovo `defer`, AST uzol, parser, analýzu a QBE generovanie.
- Podporiť `defer call();` aj `defer { ... }`.
- Zaručiť LIFO poriadie a korektné vykonanie pri normálnom opustení bloku, `return`, `break` aj `continue`.
- Správne zachovať návratovú hodnotu, ak ju odložený kód následne zmení.
- Aktualizovať AST prechody používané resolverom a manglerom, highlighting a testy.
- Pokryť správanie end-to-end testami cez existujúci `toolchain/tests` harness.

## Neciele a zámery na neskôr

- Go-like function-scope, runtime zoznam odložených akcií alebo okamžité vyhodnotenie argumentov pri registrácii.
- Unwind pri `process::exit`, `abort`, bounds-check failure alebo inom okamžitom ukončení procesu.
- `return`, vnorený `defer` a skoky `break`/`continue` smerujúce z odloženého tela von.
- Optimalizácia zdieľanými cleanup blokmi; prvá implementácia môže cleanup inline skopírovať na jednotlivé exit cesty.
- Zmeny štandardnej knižnice alebo nové ukážkové programy nie sú potrebné.

## Syntax

```blom
defer resource.close();

defer {
    mem::free(buffer);
    io::println("cleanup");
}
```

`defer` je rezervované slovo. Za ním nasleduje buď jedno volanie ukončené `;`, alebo blok bez koncového `;`. Volanie môže byť obyčajné, modulovo kvalifikované, metóda, generickej funkcie alebo dynamickej metódy; návratová hodnota sa ignoruje rovnako ako pri existujúcom expression statement. Samostatné priradenie ani iný výraz v jednoriadkovej forme nie je súčasťou prvej verzie; na zložitejšie akcie slúži blok.

## Sémantika

### Registrácia a hranice

- Akcia sa zaregistruje, až keď vykonávanie dosiahne jej `defer`; akcia v neprejdenej vetve sa nevykoná.
- Telo funkcie je najvonkajší blok. Každý samostatný, podmienený, `match` alebo iný lexikálny blok má vlastnú hranicu.
- Pri opustení bloku sa jeho akcie vykonajú v opačnom poradí registrácie. Vnorené bloky sa ukončia skôr než vonkajšie.
- Telo slučky je blok vykonaný pre každú iteráciu. Jeho `defer` sa preto spustí na konci každej iterácie, nie až pri opustení funkcie.
- `continue` najprv vykoná akcie až po hranicu cieľovej slučky a potom pokračuje na `step` (ak existuje) alebo podmienku. `break` vykoná rovnaký cleanup a prejde za slučku. `return` vykoná všetky aktívne bloky až po hranicu funkcie.

### Vyhodnotenie

Sémantika je Zig-like: odložené volanie vrátane argumentov a celý odložený blok sa vyhodnotia až pri opustení bloku. Premenné sa čítajú cez ich existujúce lexikálne stack sloty, takže cleanup vidí ich aktuálny stav. Nie je potrebná closure ani alokácia.

Návratová hodnota je výnimka z tohto „late evaluation“ správania: výraz za `return` sa vyhodnotí a skopíruje do dočasného slotu **pred** cleanupom. Pri agregátoch ide o skutočnú hodnotovú kópiu, nie len o zachovanie pôvodnej adresy. Až potom sa vykonajú defery a funkcia vráti uloženú hodnotu.

### Riadiace príkazy v odloženom tele

- `return` a ďalší `defer` sú v odloženom tele zakázané.
- `break` alebo `continue`, ktoré by opustili odložené telo, sú zakázané.
- Slučka deklarovaná vnútri odloženého bloku môže používať vlastné `break` a `continue`.
- Odložený blok sa započíta do typechecku na mieste deklarácie, ale nepovažuje sa za blok, ktorý sám ukončí funkciu pri kontrole `alwaysReturns`.

## Možné prístupy

### 1. Go-like function-scope

`defer call(args)` by vyhodnotil argumenty pri registrácii a všetky akcie vykonal až pri návrate z funkcie. Je známou konvencou, ale podmienené akcie a akcie v slučkách by vyžadovali runtime zaznamenávanie, kapacitnú štruktúru a skryté snapshot sloty. Defer v opakovanej iterácii by navyše meškal cleanup až do konca funkcie. Tento variant nebol zvolený.

### 2. Blokový defer iba pre jedno volanie

Umožnil by statický inline cleanup bez runtime štruktúr, ale každá akcia by potrebovala vlastný príkaz a zdieľanie lokálnych premenných cleanupu by bolo nepohodlné. Je menší, no zbytočne obmedzuje časté použitie na viac akcií. Tento variant nebol zvolený.

### 3. Blokový defer pre volanie aj blok — zvolený

Obe formy majú rovnakú lexikálnu a LIFO sémantiku. Zapadajú do existujúcich scope, slučok a blokov jazyka a nevyžadujú úpravu QBE alebo runtime. Cenou je duplikovanie emitovaného cleanupu pri viacerých exit cestách a potreba korektného unwindu pri skokoch.

## Návrh implementácie

### Tokeny, AST a parser

- Pridať token a mapovanie rezervovaného slova v `toolchain/tokens/tokens.go` a `toolchain/lexer/consumers/identifier.go`.
- Pridať `ast.Defer` s `Body` a `Loc`, jeho `NodeKind` a prechod potomkom v `toolchain/ast/walk.go`. Prechod je nevyhnutný pre resolver, mangler a demangler.
- Vetva `Parser.parseStatement` odovzdá spracovanie novému `parseDefer`; jednoriadková forma spotrebuje vlastný `;`, bloková forma nie.

### Analyzer

- Pridať dispatch a `analyzeDefer`; analyzovať telo na mieste deklarácie, aby boli dostupné typy a lexikálne premenné a vyplnil sa `AnalysisContext`.
- Sledovať hranicu odloženého tela a úroveň vnorenia slučiek, aby analyzer odlíšil vnútorné slučky od zakázaných skokov von.
- Ponechať kontrolu existujúcich pravidiel pre volania, navrátené hodnoty a neplatné skoky mimo slučky.

### QBE codegen

- Do `Codegen` pridať compile-time zásobník defer rámcov zodpovedajúci stacku scope. Každý rámec drží akcie v poradí registrácie.
- Funkcia aj každý `block()` otvoria rámec. Pri normálnom neukončenom konci bloku emitujú jeho akcie v LIFO poradí; compile-time rámec zložia aj po terminátore, ale neemitujú druhý cleanup do mŕtveho bloku.
- `return` najprv vyhodnotí a uloží výsledok, emituje cleanup všetkých aktívnych rámcov a až potom `Ret`. Bez výsledku sa uloženie vynechá; existujúci zero-return pre `main` sa zachová.
- Každý loop záznam získa defer hĺbku pred telom. `break`/`continue` emitujú iba akcie nad touto hĺbkou.
- Normálne opustenie tela slučky a jej `step` zostanú v existujúcom poradí QBE blokov.
- Využiť existujúce `slot`, `store`, `load`, `convert`, `Jmp` a `Ret`; balík `qbe/ir` sa nemení.
- Cleanup emitovací kód nesmie meniť compile-time zoznam aktívnych deferov, pretože ostatné cesty stále potrebujú vlastné kópie cleanupu.

### Editori a dokumentácia

- Pridať `defer_statement` do `tree-sitter-blom/grammar.js`, corpus testy a zregenerovať `src/grammar.json`, `src/node-types.json` a `src/parser.c` pomocou projektom pinnutého `tree-sitter-cli`.
- Pridať `defer` medzi keyword highlighty v tree-sitter queries, Zed queries a `www/blom-textmate-grammar.json`.
- Na `main` doplniť syntax a stručnú blokovú sémantiku do koreňového `README.md`; dokumentácia `www/src` sa na tejto vetve nemení.

## Verifikácia

- Lexer/parser pokryjú kľúčové slovo, obe formy a správne spotrebovanie semikolonov.
- End-to-end programy pokryjú LIFO, vnorené bloky, fallthrough, neprejdene vetvy, `return`, návrat snapshotu skalára aj structu, `break`, `continue`, `step`, opakované iterácie, `if` a `match`.
- Chybové testy pokryjú nepovolenú formu, vnorený `defer`, `return` a navonok smerujúce `break`/`continue`, pričom povolené skoky vo vnútornej slučке ostanú funkčné.
- Tree-sitter corpus pokryje oba syntaktické tvary.
- Spustiť cielené testy, kompletné `moon run toolchain:test`, tree-sitter generovanie/test a relevantné Go testy pre nekompromitujúcu kontrolu regresií.

## Rozhodnutia ponechané na implementátora

- Presné názvy interných typov a pomocných metód a formulácia nových diagnostických hlásení v štýle existujúceho kompilátora.
- Rozdelenie end-to-end prípadov medzi jeden alebo niekoľko `.blom` testovacích súborov.
- Drobné refaktoringy potrebné na zdieľanie cleanup emitovania bez zmeny existujúceho správania.
