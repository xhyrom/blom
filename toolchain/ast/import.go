package ast

import "blom/tokens"

// Import brings a module into scope:
//
//	import std/string;              // string::len(...)
//	import std/string as text;      // text::len(...)
//	import std/list::List;          // List<i32>
//	import std/map::{Map, Entry};
//	import std/math::{max as maximum};
//	import std/io::*;               // every public item
type Import struct {
	Path  string
	Alias string
	// Items are the names imported directly (with ::name or ::{...}).
	Items []ImportItem
	// Glob imports every public item (::*).
	Glob bool
	// Public re-exports the imported items (`import @public ...`): modules
	// importing this one can use them as if they were declared here.
	Public bool
	Loc    tokens.Location
}

// ImportItem is one imported name, optionally renamed.
type ImportItem struct {
	Name  string
	Alias string
	Loc   tokens.Location
}

// LocalName is the name the item has in the importing file.
func (i ImportItem) LocalName() string {
	if i.Alias != "" {
		return i.Alias
	}
	return i.Name
}

func (i Import) Kind() NodeKind {
	return ImportNode
}

func (i Import) Location() tokens.Location {
	return i.Loc
}
