# go-analyzer-no-value-mutation

A Go analyzer that reports code that changes a value of a type the module declares, or could: an assignment inside one, an address of its storage, and a pointer to a type that holds one. A value comes from its type's parse function and never changes after; a changed copy comes from the parse function too.

## What it reports

Values are classified by [go-facts-struct-roles](https://github.com/ianflanagan1/go-facts-struct-roles), from the code alone. A **value type** is a project value struct (one with a parse function, `Parse…` or `parse…` returning `(T, error)`, or one with no tags, no pointer-receiver method, no shell marker and no collection), or a project named type whose underlying type is basic or an array of value-safe elements (`type Port int`, `type Digits [3]Digit`). A type **holds a value** when it is a value type, or an unnamed array, slice, map or chan whose element holds one, or an unnamed struct with a field that holds one; not through a named type that isn't a value type, so a shell struct with a value field doesn't. Built-in, standard-library and other modules' types and type parameters are never values.

It reports:

- **An assignment inside a value**: `=`, an operator assignment, `++`, `--` or a range clause that assigns, whose target is a field selected or an array element indexed from a value, through any parentheses, embedded fields or pointer dereference: `v.Port = 1`, `v.Server.Port++`, `cfgs[i].Port = 1` for a `[]Config`, `d[0] = x` for `type Digits [3]Digit`, `holder.Port = 1` where `holder` embeds a value, `p.Load().Port = 1`, `for _, v.Port = range ports`. Also an assignment through a pointer to a value, `*p = other`. In the type's own package and parse function too, and on copies too.
- **An address of storage inside a value**: `&v.Port`, `&v.Codes[0]`, `&shell.Config.Port`; slicing an array that is, or is inside, a value (`d[:]`, `v.Codes[:]`), which aliases it; and calling a method with a pointer receiver on storage inside a value, which takes its address (`v.When.UnmarshalText(b)` for a `time.Time` field, a promoted pointer method of an embedded third-party struct).
- **A pointer to a type that holds a value**, wherever it is made or named:
  - a pointer type written anywhere: `*Config` in a field, parameter, result, variable, conversion, type assertion, type argument, constraint or named type, and inside `[]*Config`, `map[K]*Port`, `func(*Server)`, `*[2]Config` or `*[]Config`;
  - a pointer receiver on a value type, `func (c *Config) Set()`, reported at the receiver with the fix "use a value receiver";
  - `&x` where `x` holds a value (`&cfg`, `&cfgs`, `&Config{…}`, `fmt.Sscan(&port)`) and `new(T)` or `new(x)` where `T` or `x` holds one;
  - a call whose result is such a pointer only because its callee was instantiated with a value: `Ptr(cfg)` from `func Ptr[T any](v T) *T`, `atomic.Pointer[Config].Load()`, a `func() *T` field of a generic struct.

Each problem is reported once. A pointer is reported where it is written or made, not at each later use of a variable of its type, so `func f() *Config` is reported at its result type and not at each call; a pointer-receiver method on a value type is reported at its receiver, not at each call. An assignment through a pointer is a second problem and is reported as well.

Without pointers to values, reflection and every library that writes through a pointer (`json.Unmarshal(b, &cfg)`, `fmt.Sscan(&p)`) can't reach a value.

These pass:

- Assigning a whole variable, `cfg = other`, and a range clause that assigns one, `for _, cfg = range cfgs`.
- Replacing an element of a slice, map or unnamed array of values, `shell.Configs[i] = c`, `arr[0] = c`, `m[k] = c`, and a field of a shell, `shell.Config = c`, `holder.Server = s`.
- Pointers to shell structs, even ones holding a value field (`&orchestrator`, `*Orchestrator`), and to built-in types not reached from a value (`&shell.Name`, `&n`).
- Reading fields and elements, value receivers, and calling a pointer-receiver method on a shell.
- Changing and pointing to built-in, standard-library, other modules' and type-parameter types.

It reports in test files too. Making a value outside its parse function is reported by [go-analyzer-no-value-construction-outside-parse-function](https://github.com/ianflanagan1/go-analyzer-no-value-construction-outside-parse-function), and what a value may hold by [go-analyzer-no-mixed-struct-roles](https://github.com/ianflanagan1/go-analyzer-no-mixed-struct-roles).

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-value-mutation/cmd/go-analyzer-no-value-mutation
go tool go-analyzer-no-value-mutation ./...
```

- **The pattern `./...`** reads the module's own packages. Its dependencies' types aren't the project's, so `all` would only check them against their own module.
- **Test files** are read too; their mutations are reported like any other. Add `-test=false` to leave them out.

It reads one build: the platform and build tags it runs with. Run it once for each build the program has.

It exits with status 3 when it reports anything.

## Known gaps

- A shell struct pointed to (`*orchestrator`) that holds a value in an exported field can be written by reflection-based libraries.
- Generic code from another module instantiated with a value type may build one, or change one, through `reflect` or through a pointer it makes and keeps inside; only a pointer it returns is seen.
- Immutable collections: values may not hold slices or maps at all until a first-party immutable collection module exists and the classifier recognises it.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
