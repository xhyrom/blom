# Hodnotové bloky a `if` výrazy pre Blom

## Zámer a motivácia

Blom má umožniť priamočiare a výrazové vetvenie bezdočasných mutable premenných a opakovaného priraďovania vo vetvách. Používateľ zvolil všeobecnú sémantiku hodnotových blokov: `if` sa stane skutočným výrazom použiteľným nielen v `val/var` inicializácii, a blok môže produkovať hodnotu svojho záverečného výrazu.

## Ciele

- Povoliť `val`/`var` inicializáciu a assignment z `if` výrazu s kompatibilnými vetvami.
- Umožniť `if` a blokové výrazy v `return`, argumentoch, aritmetike, compound assignment a ďalších existujúcich expression kontextoch.
- Podporiť vnorené bloky, `else if`, literály a existujúce implicitné typové konverzie.
- Exaktne odlíšiť posledný expression statement od hodnoty bloku.
- Zovšeobecniť hodnotové bloky aj pre block arms existujúceho `match`.
- Zachovať správanie riadiacich skokov, scope, implicitných konverzií a QBE ABI pre skaláry aj agregáty.
- Aktualizovať AST walk, tree-sitter, dokumentáciu a testy.

## Neciele a anti-ciele

- Žiadny implicitný návrat z funkcie na základe tail expression jej tela; funkcie naďalej používajú `return`.
- Žiadná implicitná nula alebo zero value pri chýbajúcom `else`.
- Žiadný nový token, runtime mechanizmus, QBE inštrukcia alebo funkcia-scope špeciálne pravidlá.
- Žiadny nový `never` typ v povrchovom type systéme; normal-completion stačí interne pri spájaní vetiev.
- Žiadna podpora volania výsledku `if` ako funkcie bez schváleného indirect-call rozšírenia.
- Žiadne všeobecné pravidlá kontextovej koercie nad rámec existujúceho `match`, ak by si vyžadovali redizajn bidirekčnej inferencie celého analyzéra.
- Žiadne nezávislé semantické výnimky iba pre `val/var`.

## Syntax a základná sémantika

```blom
val absolute = if n < 0 {
    -n
} else {
    n
};

var selected = if enabled {
    val temporary = compute();
    temporary * 2
} else {
    0
};
```

- Posledný výraz bloku **bez `;`** je jeho hodnota.
- Posledný výraz bloku **s `;`** je obyčajný statement; jeho hodnota sa zahodí a blok má typ `void`.
- Prázdny blok a blok bez tail výrazu majú typ `void`.
- Všetky predchádzajúce expression statements naďalej vyžadujú `;`.
- Deklarácie, `return`, `break` a `continue` nemožno použiť ako tail expression; ich prípadný chýbajúci `;` ostáva chybou.
- `if` a blok sa môžu použiť ako statements a ich prípadná hodnota sa zahodí, podobne ako pri existujúcom `match`.

Príklad typovej chyby:

```blom
if condition {
    1;
} else {
    2
}
```

Prvá vetva je `void`, druhá `i32`; nepôjde o kompatibilné hodnotové vetvy.

## Hodnotové `if` a `else`

- Hodnota-producing `if` musí mať `else`. `if` bez `else` má typ `void`; ak jeho then vetva normálne produkuje ne-`void` tail, analyzer ohlási chýbajúcu `else` vetvu namiesto vymyslenia implicitnej hodnoty.
- Statement `if condition { do_something(); }` ostáva nezmenené.
- Obe normálne produkujúce vetvy sa typovo zjednotia pravidlami existujúceho `match`: `isAssignable` v oboch smeroch, numeric literals a widening, arrays/slices, interfaces a otvorené generic varianty.
- `else if` je rekurzívne vnorený `if` v syntetickom else bloku a jeho value musí byť tail tohto bloku, nie zahodený structural statement.
- Kontextová adopcia variantov prejde grouped expressions, `if` vetvy a tail bloku, aby fungovali prirodzené výrazy ako `Option` z `None`/`Some(...)` podľa deklarovaného alebo odvodeného typu.

## Divergentné vetvy a riadiace skoky

- `return` naďalej ukončí obklopujúcu funkciu; `break`/`continue` naďalej cielia na najbližšiu slučku.
- Vetva, ktorá nemôže normálne dokončiť blok, neprispeje `void` do spojenia typov. Ak druhá vetva produkuje hodnotu, tá určí výsledkový typ.
- Ak normálne nedokončia ani jednu z väzieb value-producing control flow, žiadny result store/load sa nevykoná po skončení takej vetvy.
- Informácia „môže blok normálne skončiť“ je nezávislá od `alwaysReturns`, pretože `break`/`continue` nie sú návrat z funkcie.
- Ak obe vetvy divergujú, `if` nemá použiteľnú normálnu návratovú hodnotu; inference premennej z takej hodnoty použije existujúcu `void` chybu.

Platný tvar bude napríklad:

```blom
val x = if condition {
    return 7;
} else {
    42
};
```

## Match block arms

Pretože hodnota patrí bloku všeobecne, aj `match` arm s blokom môže produkovať svoj tail:

```blom
val result = match n {
    0 => {
        log_zero();
        10
    },
    _ => 20,
};
```

Existujúce `Match.Type`, `ArmTypes`, scope a konverzie ostanú mechanizmom na zjednotenie ramien. Výsledok sa uloží iba ak sa arm normálne dokončí.

## Možné prístupy

### 1. Prepísať iba `val/var` inicializáciu na skryté vetvenie

Pridanie osobitného pravidla pre deklaráciu by bolo lokálne, ale neposkytlo by skutočný `if` výraz ani všeobecnú hodnotu blokov. Vyžadovalo by mutation/temporary odvod a rozdielne správanie pri iných kontextoch. Používateľ tento variant nezvolil.

### 2. Odvodiť tail z posledného `Body` a použiť QBE `phi`

Menej AST polí by znamenalo hádanie významu structural `if`/`match`/blokov. QBE phi by navyše vyžadovalo presnú zbierku predecessorov pre vnorené vetvy, aggregáty a divergentné cesty. Tento variant nebol zvolený.

### 3. Explicitný `Block.Value`, spoločný typ a result slot — zvolený

`ast.Block` dostane `Value Node` a analyzovaný `Type`; `ast.If` dostane spoločný `Type`. Parser presne oddelí statements a tail. Kompilácia zopakuje osvedčený model `match`: result slot iba pre ne-`void` výsledok, konverzia a uloženie na každej normálne dokončenej vetve a poľadované load na spoločnom konci. `slot/store/load` už podporujú scalars, strings, slices, arrays, structs, enums a pointer/interface hodnoty.

## Implementačný návrh

### AST a prechod

- `ast.Block`: doplniť `Value Node` a analyzérom nastavený `Type`.
- `ast.If`: doplniť analyzérom nastavený spoločný `Type`.
- `ast.Inspect`: prejsť `Block.Value` za `Body`, aby resolver a mangler spracovali volania a cesty v tail výraze.
- Zachovať jeden `ast.If` pre statement aj expression a existujúci AST API query model.

### Parser

- V `parseBlock` odlíšiť tail pred `}` bez bodkočiarky od normálnych statements.
- Výrazovo kompatibilný structural `if`, `match` alebo blok na konci bloku považovať za jeho tail. V statement kontexte sa ich výsledok zahodí, takže structural statement chovanie ostáva zachované bez potreby kontextovo hádať dva rôzne parser významy.
- Umožniť chýbajúci `;` iba pri tail výraze, nie pri deklaráciách alebo riadiacich príkazoch.
- Zachovať structural statement dispatch na začiatku statementu, aby nasledujúci identifikátor za `if` nebol omylom pripojený ako infix call.
- Zachovať `noStructLiteral` správanie v podmienkach.
- Zmeniť synthetic `else if` blok tak, aby vnorený `if` uchoval ako jeho `Value`.

### Analyzer

- `analyzeBlock` analyzuje `Body`, potom `Value` v tom istom scope a vráti/uloží jeho typ alebo `void`.
- Pridať interné normal-completion rozpoznanie pre bloky a structural control flow; nezmiešavať ho s `alwaysReturns`.
- `analyzeIf` zriedi typ vetiev podľa `analyzeMatch`, overí missing-`else` a uloží výsledkový typ.
- Rozšíriť adopciu otvorených variantov cez `if` a `Block.Value`.
- Doplniť block arm hodnoty do existujúceho `analyzeMatch`; zachovať `Match.ArmTypes` pre codegen.
- Zachovať existujúce lexikálne scope a typecheck všetkých statements vrátane nedosiahnuteľných.

### QBE codegen

- Združiť statement a expression kompiláciu bloku/`if` tak, aby používali jednu internú cestu s voliteľným result slotom a zahodením výsledku.
- Vyhodnotiť condition raz a každú zvolenú vetvu raz.
- Uložiť výsledok iba ak builder nie je po vetve ukončený terminatorom; `jumpUnlessTerminated` zostane zachovaný.
- Match block arm prevedie na block-expression cestu a uloží ne-`void` arm hodnotu cez existujúce `ArmTypes`/`Match.Type`.
- Zachovať samostatný function-body parameter scope a žiadny implicitný funkčný return.
- `qbe/ir` sa nemení.

### Tree-sitter, editori a dokumentácia

- Povoliť `if` a blok v `_expression` bez zmeny existujúceho `if_statement` AST názvu.
- Pridať voliteľné `value` pole na koniec `block` a overiť GLR konflikty so `struct_expression`.
- Doplniť corpus pre `val/var`, `else if`, standalone block a tail verzus semicolon; nedoplňovať do tohto PR široko chýbajúcu `match` gramatiku, pretože match block arms pokryjú kompilátorové E2E testy.
- Zregenerovať `grammar.json`, `node-types.json` a `parser.c` pinnutým CLI.
- Keyword queries a TextMate už `if`/`else` poznajú; zmeny iba ak overenie ukáže konkrétnu medzeru. Zed grammar pin sa zvýši až pri separátnom sync tree-sitter mirror repozitára, nie proti neexistujúcemu commitu v tomto PR.
- README doplní syntax tail bloku, `value` verzus `value;`, else pravidlo a základný chovateľský kontext.

## Verifikácia

- Parser testy sémanticky odlíšia `Body` a `Value`, missing semicolons a `else if` tail.
- E2E happy path: inferovaný/explicitný `val` a `var`, assignment, compound assignment, call argument, arithmetic, `return if`, nested `if`/blocks, `else if`.
- Typy: numeric widening v oboch poradiach, strings, struct, arrays/slices, generic enum Option/Result a match block arms.
- Control flow: `return` jednou alebo oboma vetvami, `break`/`continue` v slučke, side effects condition/vetvy iba raz.
- Chyby: nekompatibilné vetvy, `void` proti value, producing `if` bez `else`, neplatný missing semicolon pred tail a inference z `void`.
- Tree-sitter corpus a parse kontrola bez `ERROR`; complete Go, QBE a iné existujúce testy pre regresie.

## Ponechané na implementátora

- Presný názov interných normal-completion a join helperov v štýle existujúceho kódu.
- Či result unifikácia zdieľa konkrétny nový helper s `match`, alebo iba jeho malú časť bez širokého refaktoringu.
- Rozmiestnenie pozitívnych prípadov medzi malý počet `.blom` fixture programov s ručne určenými golden výstupmi.
