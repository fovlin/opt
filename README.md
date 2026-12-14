# opt

A POSIX-style command-line option parser for Go.

The standard `flag` package follows a `-flag value` convention that feels awkward if you spend your day in a Unix shell: short options have to be spelled out, `-abc` cannot be combined, and long options need separate registration. `opt` was built for exactly those irritations — it lets you write `-v`, `--verbose`, `-abc`, and `--key=value`, the same way you type any other command in a terminal.

## Features

- **Short and long options** — `-v` and `--verbose` can bind to the same variable, registered in one call
- **Combinable short options** — `-abc` is the same as `-a -b -c`
- **`--key=value` support** — equals-form long options are handled directly
- **Boolean switches never swallow arguments** — the token after `-v` is never mistaken for its value; it goes to `Args`
- **Boolean switches can trigger functions** — `BoolFunc` binds an option to an action
- **Independent parsers** — every `Parser` owns its option table, so one process can parse global options, subcommand options and REPL commands without shared state
- **Zero dependencies** — standard library only

## Install

```bash
go get github.com/fovlin/opt
```

## Quick start

```go
package main

import (
	"fmt"
	"os"

	"github.com/fovlin/opt"
)

func main() {
	var (
		verbose bool
		output  string
		name    string
	)

	parser := opt.New()
	parser.BoolSwitch(&verbose, "v", "verbose")
	parser.StringVar(&output, "o", "output", "out.bin")
	parser.StringVar(&name, "", "name", "") // long option only
	parser.BoolFunc("h", "help", func() {
		fmt.Println("usage: app [-v] [-o dir] [--name n] files...")
		os.Exit(0)
	})

	if err := parser.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("verbose:", verbose)
	fmt.Println("output :", output)
	fmt.Println("name   :", name)
	fmt.Println("args   :", parser.Args())
}
```

```bash
$ app -v -o dist --name demo a.txt b.txt
verbose: true
output : dist
name   : demo
args   : [a.txt b.txt]
```

For programs with a single option table, the package-level functions work the
same way and parse `os.Args`:

```go
opt.StringVar(&output, "o", "output", "out.bin")
if err := opt.Parse(); err != nil { ... }
fmt.Println(opt.Args())
```

## API

### Parsers

| Function | Description |
| --- | --- |
| `New() *Parser` | Create an independent, reusable option table |

### Registration

Every function below is a method on `*Parser`; the package-level functions of
the same name delegate to a shared default parser.

| Function | Description |
| --- | --- |
| `StringVar(&v, short, long, def)` | Register a string option with both short and long names |
| `ShortStringVar(&v, name, def)` | Register a short string option only (`-n`) |
| `LongStringVar(&v, name, def)` | Register a long string option only (`--name`) |
| `BoolSwitch(&v, short, long)` | Register a boolean switch with both short and long names |
| `ShortBoolSwitch(&v, name)` | Register a short boolean switch only (`-n`) |
| `LongBoolSwitch(&v, name)` | Register a long boolean switch only (`--name`) |
| `BoolFunc(short, long, fn)` | Register a boolean switch that calls `fn` when set |

### Parsing

| Function | Description |
| --- | --- |
| `(*Parser).Parse(args []string) error` | Parse the arguments after the program name |
| `(*Parser).Args() []string` | Positional arguments from the last successful parse |
| `Parse() error` | Parse `os.Args` with the default parser |
| `Args() []string` | Positional arguments of the default parser |
| `ParseLine(line string) []string` | Split a command line with quotes and escapes |

## Differences from the standard `flag` package

Switch if these help; otherwise there is no reason to migrate:

| Behavior | `flag` | `opt` |
| --- | --- | --- |
| Combinable short options | No | Yes, `-abc` |
| Short / long names | Registered separately | Both in one call |
| `--key=value` | Yes | Yes |
| `--flag=false` | Yes | **No** — a boolean switch is `true` whenever present |
| Single `-` | Treated as an argument | Treated as an argument |
| Function-style switch | Build it yourself | `BoolFunc` |

## Design notes

A few deliberate trade-offs, documented here so they are not mistaken for oversights:

- **Parsers are independent.** Registration, callbacks and positional arguments belong to a `Parser`, not to the package. Reusing one parser for repeated parses (a REPL, for example) is supported; the option table persists across calls.
- **Boolean switches take no value.** `BoolFlag.SetValue` consumes no argument and exists only to satisfy the `Value` interface — a boolean switch has no "value", so arguments never pass through it.
- **The program name is not parsed.** `Parse` expects the arguments after the executable path, and the package-level `Parse()` scans `os.Args[1:]`, so the executable path never leaks into `Args`.
- **Unknown options are an error.** No silent ignoring — a typo fails loudly instead of looking like it worked.
- **A missing value is an error.** `--port` at the end of the argument list fails instead of being dropped.

## License

See the LICENSE file in this repository.
