// Command printversion prints version.String, so a test can build it with
// the linker flag a release sets.
package main

import (
	"fmt"

	"github.com/die-net/stela/internal/version"
)

func main() {
	fmt.Println(version.String())
}
