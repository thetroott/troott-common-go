package tests

import (
	"testing"

	commonrandom "github.com/thetroott/troott-common-go/random"
)

func TestRandomGenerators(t *testing.T) {
	code, err := commonrandom.RandomCode(24, true)
	if err != nil || len(code) != 24 {
		t.Fatalf("RandomCode() = %q, %v", code, err)
	}
	alpha, err := commonrandom.RandomAlpha(18)
	if err != nil || len(alpha) != 18 {
		t.Fatalf("RandomAlpha() = %q, %v", alpha, err)
	}
	number, err := commonrandom.RandomNum(12)
	if err != nil || len(number) != 12 {
		t.Fatalf("RandomNum() = %q, %v", number, err)
	}
}
