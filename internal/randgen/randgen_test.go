package randgen_test

import (
	"testing"

	"github.com/joelkariyalil/promise-verse/internal/randgen"
	"github.com/stretchr/testify/suite"
)

type RandGenTestSuite struct {
	suite.Suite
}

func TestRandGenTestSuite(t *testing.T) {
	suite.Run(t, new(RandGenTestSuite))
}

func (s *RandGenTestSuite) TestGenerateRandIndex() {
	indexMaxWindow := 10
	generatedIndex := randgen.GenerateRandIndex(indexMaxWindow)

	s.Require().GreaterOrEqual(generatedIndex, 0)
	s.Require().LessOrEqual(generatedIndex, indexMaxWindow)
}
