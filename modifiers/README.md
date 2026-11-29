# modifiers

```go
import "github.com/altessa-s/go-normalize/modifiers"
```

Modifier types, a concurrency-safe registry and the built-in modifiers used by [`normalize`](../README.md) tags.

## Built-in modifiers

| Name                    | Applies to                        | Effect                                                                          |
|-------------------------|-----------------------------------|---------------------------------------------------------------------------------|
| `trim`                  | `string`, pointers to `string`    | Removes leading and trailing white space                                        |
| `lowercase`             | `string`, pointers to `string`    | Converts to lower case                                                          |
| `uppercase`             | `string`, pointers to `string`    | Converts to upper case                                                          |
| `nil_on_empty`          | pointers to `string`              | Sets the innermost pointer to nil when the string is empty                      |
| `remove_bad_symbols`    | `string`, pointers to `string`    | Removes control, format (bidi, zero width, tag) and separator characters        |
| `remove_empty_elements` | `[]string`, `[]*string`           | Drops nil and blank elements                                                    |
| `collapse_spaces`       | `string`, pointers to `string`    | Replaces each run of white space with one ASCII space; does not trim            |
| `slug(sep=-;max=N)`     | `string`, pointers to `string`    | Transliterates to ASCII words, optionally limited to N bytes                    |
| `truncate(max=N)`       | `string`, pointers to `string`    | Keeps at most N runes, never splitting a character                              |
| `digits_only`           | `string`, pointers to `string`    | Keeps the ASCII digits 0-9                                                      |
| `email`                 | `string`, pointers to `string`    | Trims and lower-cases the domain after the last `@`; does not validate          |
| `nil_on_zero`           | pointers of any type              | Sets the innermost pointer to nil when it points to a zero value                |
| `empty_on_nil`          | pointers of any type              | Points nil pointers, through the chain, at new zero values                      |
| `dedupe`                | slices of strings, numbers, bools | Removes repeats and keeps first occurrences; other slices are unchanged         |
| `utc`                   | `time.Time`, pointers to it       | Converts to UTC; the instant is unchanged                                       |
| `truncate_time(unit=U)` | `time.Time`, pointers to it       | Rounds down to a multiple of U (`1s`, `.5s`, `500ms`, or a bare unit like `us`) |
| `clamp(min=A;max=B)`    | integers and floats               | Limits to [A, B]; either bound may be omitted; NaN is left unchanged            |
| `url`                   | `string`, pointers to `string`    | Lower-cases scheme and host, drops default ports, empty path becomes `/`        |

Named string types keep their type. `url` keeps query and fragment and only trims relative, opaque or unparsable URLs. `remove_bad_symbols`
keeps a zero width joiner between two emoji and the tags of the RGI subdivision flags (England, Scotland, Wales), turns invalid UTF-8 into U+FFFD, and
empties a string made only of removed characters. A missing or invalid `max` makes `truncate` fail with `ErrInvalidParameter`, as do a
missing or non-positive `unit` for `truncate_time` and `clamp` bounds that are absent, not numbers, outside the field type's range or out of
order.

## Slugs

Use `normalize:"slug"` for hyphen-separated words, `normalize:"slug(sep=_;max=40)"` to customize the separator and length, or
`modifiers.Slugify("Привет, Café!", "", -1)` for direct use. The example returns `privet-cafe`. An empty separator uses `-`. The optional tag
parameter `max` must be a non-negative integer. In direct calls, a negative limit means unlimited length. The limit counts bytes, including
separators, and keeps the longest prefix of whole words. If the first word exceeds the limit, the result is empty.

Slugification applies Unicode NFKD and removes combining marks. It also folds common Latin letters such as `æ → ae`, `ø → o` and `ß → ss`.
Runs of characters outside `a–z` and `0–9` after transliteration and lowercasing become a single separator between words.

The Cyrillic mapping follows an [ICAO Doc 9303, Part 3](https://www.icao.int/publications/documents/9303_p3_cons_en.pdf) style.
It uses fixed mappings across languages and word positions, with additional mappings for the full Kazakh alphabet. Uppercase and lowercase
letters yield the same output.

| Cyrillic letters                | ASCII equivalents               |
|---------------------------------|---------------------------------|
| а б в г д е ё ж з               | a b v g d e e zh z              |
| и й к л м н о п р               | i i k l m n o p r               |
| с т у ф х ц ч ш щ               | s t u f kh ts ch sh shch        |
| ъ ы ь э ю я                     | ie y (omitted) e iu ia          |
| ґ є і ї ў                       | g ie i i u                      |
| ә ғ қ ң ө ұ ү һ                 | a g k n o u u h                 |

## Key types

| Identifier               | Description                                                                                         |
|--------------------------|-----------------------------------------------------------------------------------------------------|
| `Modifier`               | `func(v reflect.Value, params map[string]string) Result`                                            |
| `Result`                 | The value to store, or the zero `Value` to leave the field as it is, and an optional `Err`          |
| `Error`                  | A modifier failure with the modifier name, field name and path; unwraps to the modifier's error     |
| `ErrInvalidParameter`    | Cause of an `Error` for a tag parameter the modifier cannot use                                     |
| `Clause`                 | A parsed tag clause: modifier name and parameters                                                   |
| `Parse`                  | Splits a clause such as `phone(region=US; strict)` into a `Clause` with a fresh parameter map       |
| `Registry`               | Name-to-modifier table; lookups take no lock, `Register` copies the table; the zero value is empty  |
| `Registrar`              | `Register(name, modifier) error`; `*Registry` implements it, the optional modules register into one |
| `DefaultRegistry`        | Returns a new, caller-owned registry holding the built-ins; no call affects another                 |
| `Registry.Clone`         | Returns an independent copy of a registry                                                           |
| `ErrInvalidRegistration` | `Register` was called on a nil registry, with an empty name or with a nil modifier                  |
| `CheckRegistrar`         | Rejects a nil `Registrar`, typed nil pointers and maps included, with `ErrInvalidRegistration`      |
| `ApplyString`            | Runs a string transform on `string` and pointer-to-`string` values                                  |
| `Apply[T]`               | Runs a transform on `T` and pointers to it; predeclared `T` also matches named types of its kind    |

## Usage

```go
registry := modifiers.DefaultRegistry()
err := registry.Register("join_words", func(v reflect.Value, params map[string]string) modifiers.Result {
	return modifiers.ApplyString(v, func(s string) (string, bool) {
		out := strings.Join(strings.Fields(s), params["sep"])
		return out, out != s
	})
})
```

Register modifiers during setup: each `Register` call copies the table so that lookups never block. Start from `NewRegistry` instead
of `DefaultRegistry` to resolve only the modifiers you register.
