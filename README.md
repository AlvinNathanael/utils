# utils

Small Go utility packages for common low-level helpers.

## Package overview

This repository currently includes:

- `byteutil`: helpers for byte conversion and Unicode-safe encoding

## Installation

```bash
go get github.com/AlvinNathanael/utils/byteutil
```

## Usage

```go
package main

import (
    "fmt"

    "github.com/AlvinNathanael/utils/byteutil"
)

func main() {
    b := byteutil.RuneToBytes('€')
    fmt.Printf("%v\n", b)
    // Output: [226 130 172]
}
```

## API

### `RuneToBytes(r rune) []byte`

Converts a single Unicode rune into its UTF-8 byte sequence.

Example:

```go
byteutil.RuneToBytes('A')    // []byte{'A'}
byteutil.RuneToBytes('€')    // []byte{0xE2, 0x82, 0xAC}
byteutil.RuneToBytes('𐍈')   // []byte{0xF0, 0x90, 0x8D, 0x88}
```

## Testing

Run the test suite:

```bash
go test ./...
```

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.
