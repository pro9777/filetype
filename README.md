# image-format

Detect file format by magic bytes (no extensions).

## Supported formats
- jpg
- jpeg
- png
- webp
- heic / heix
- avif
- gif
- bmp
- tiff
- ico
- zip
- pdf

## Install

```bash
go get github.com/pro9777/go-filetype
```
## Usage

```go
package main

import (
	"fmt"

	filetype "github.com/pro9777/go-filetype"
)

func main() {
	format, err := filetype.DetectFormat("input.png")
	fmt.Println(format)
	fmt.Println(err)
}
```
## Usage (from bytes)

```go
package main

import (
	"fmt"
	"os"

	filetype "github.com/pro9777/go-filetype"
)

func main() {
	buf, _ := os.ReadFile("input.png")

	kind, err := filetype.Match(buf)
	if err != nil || kind == filetype.Unknown {
		fmt.Println("unknown file type")
		return
	}

	switch kind.Extension {
	case ".png":
		fmt.Println("PNG image")
	case ".jpg", ".jpeg":
		fmt.Println("JPEG image")
	default:
		fmt.Println("other:", kind.Format)
	}
}
```