package novaluemutation_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-facts-struct-roles/structroles"

	"github.com/ianflanagan1/go-analyzer-no-value-mutation/novaluemutation"
)

// Fixtures live under testdata/src at dotted import paths, such as
// example.com/fieldassign, so that they don't count as the standard
// library's. The fixtures under example.com are the project's own, and
// example.com/model declares the types most of them use;
// other.org/thirdparty stands for another module.

func run(t *testing.T, pkg string) {
	t.Helper()
	analysistest.Run(t, analysistest.TestData(), novaluemutation.NewAnalyzer(structroles.NewAnalyzer()), pkg)
}

func TestAssigningAFieldOfAValueIsReportedEvenInItsParseFunctionAndOnACopy(t *testing.T) {
	run(t, "example.com/fieldassign")
}

func TestAssigningAnElementOfAValueArrayOrAFieldOfAValueInASliceIsReported(t *testing.T) {
	run(t, "example.com/arrayelementassign")
}

func TestARangeClauseThatAssignsInsideAValueIsReported(t *testing.T) {
	run(t, "example.com/rangeassign")
}

func TestAssigningAValueThroughAPointerIsReported(t *testing.T) {
	run(t, "example.com/pointerassign")
}

func TestTakingTheAddressOfStorageInsideAValueIsReported(t *testing.T) {
	run(t, "example.com/addressofpart")
}

func TestSlicingAnArrayThatIsOrIsInsideAValueIsReported(t *testing.T) {
	run(t, "example.com/arrayslice")
}

func TestAPointerTypeToATypeThatHoldsAValueIsReportedWhereItIsWritten(t *testing.T) {
	run(t, "example.com/pointertype")
}

func TestAPointerReceiverOnAValueTypeIsReportedAtTheMethodNotAtItsCalls(t *testing.T) {
	run(t, "example.com/pointerreceiver")
}

func TestAddressOfAndNewMakingAPointerToAValueAreReported(t *testing.T) {
	run(t, "example.com/pointertovalue")
}

func TestACallWhosePointerToAValueResultComesFromInstantiationIsReported(t *testing.T) {
	run(t, "example.com/pointercall")
}

func TestAPointerMethodCalledOnStorageInsideAValueIsReported(t *testing.T) {
	run(t, "example.com/implicitaddress")
}

func TestAValueReachedThroughAnEmbeddedFieldIsReported(t *testing.T) {
	run(t, "example.com/embedding")
}

func TestAValueWhoseParseFunctionAnotherPackageKeepsUnexportedIsReported(t *testing.T) {
	run(t, "example.com/crosspackage")
}

func TestAMutationInATestFileIsReported(t *testing.T) {
	run(t, "example.com/testfiles")
}

func TestReplacingWholeVariablesAndElementsPointingToShellsAndReadingValuesPass(t *testing.T) {
	run(t, "example.com/allowed")
}

func TestBuiltInStandardLibraryThirdPartyAndTypeParameterTypesAreNotReported(t *testing.T) {
	run(t, "example.com/foreign")
}

func TestTheModelPackagesParseFunctionsAndShellMethodsPass(t *testing.T) {
	run(t, "example.com/model")
}

// The standard library's packages here have no comment that analysistest
// would read as a want expectation, as runtime's and time's do.
func TestTheStandardLibrarysOwnCodeIsNotReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), novaluemutation.NewAnalyzer(structroles.NewAnalyzer()), "flag", "strconv")
}
