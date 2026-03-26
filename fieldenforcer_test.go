package fieldenforcer_test

import (
	"testing"

	"github.com/Shikugawa/fieldenforcer"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fieldenforcer.Analyzer, "basic")
}
