# fieldenforcer

A Go linter that enforces explicit initialization of all struct fields.

## Overview

When initializing a struct, it is easy to accidentally omit fields — especially after adding new fields to an existing struct. `fieldenforcer` catches these omissions by requiring that every field be explicitly set in struct literals annotated with `// fieldenforcer:enable`.

```go
type User struct {
    Name string
    Age  int
}

// fieldenforcer:enable
user := User{
    Name: "Alice",
    // Age is not set → linter reports an error
}
```

## Installation

```bash
go install github.com/Shikugawa/fieldenforcer/cmd/fieldenforcer@latest
```

## Usage

Run against a package:

```bash
fieldenforcer ./...
```

### Annotating struct literals

Place the `// fieldenforcer:enable` comment on the line immediately before the assignment or declaration. The linter will then verify that all fields of the struct are explicitly set.

**Short variable declaration**

```go
// fieldenforcer:enable
user := User{
    Name: "Alice",
    Age:  30,
}
```

**`var` declaration**

```go
// fieldenforcer:enable
var user = User{
    Name: "Alice",
    Age:  30,
}
```

**Pointer**

```go
// fieldenforcer:enable
user := &User{
    Name: "Alice",
    Age:  30,
}
```

Without the annotation, the linter does not report anything — existing code is unaffected until you opt in.

## Use as an analysis pass

`fieldenforcer` exposes a standard `golang.org/x/tools/go/analysis` analyzer, so it can be embedded in custom lint runners or used with `go vet`:

```go
import "github.com/Shikugawa/fieldenforcer"

// Pass fieldenforcer.Analyzer to your multichecker or analysis driver.
```

## License

MIT
# fieldenforcer
