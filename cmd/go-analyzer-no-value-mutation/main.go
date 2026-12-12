// Command go-analyzer-no-value-mutation runs the novaluemutation analyzer. Run it on the pattern
// ./... to read the module's own packages, test files among them.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-value-mutation/novaluemutation"
	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

func main() {
	singlechecker.Main(novaluemutation.NewAnalyzer(structroles.NewAnalyzer()))
}
