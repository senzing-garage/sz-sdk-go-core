package getversion

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseSenzingVersion(test *testing.T) {
	test.Parallel()

	testCases := []struct {
		name        string
		versionJSON string
		expected    int
		expectErr   bool
	}{
		{name: "valid", versionJSON: `{"VERSION":"4.1.3"}`, expected: 40103, expectErr: false},
		{name: "valid with extra parts", versionJSON: `{"VERSION":"4.2.0.25100"}`, expected: 40200, expectErr: false},
		{name: "too few parts", versionJSON: `{"VERSION":"4.1"}`, expected: 0, expectErr: false},
		{name: "bad JSON", versionJSON: `{`, expected: 0, expectErr: true},
		{name: "bad major", versionJSON: `{"VERSION":"x.1.3"}`, expected: 0, expectErr: true},
		{name: "bad minor", versionJSON: `{"VERSION":"4.x.3"}`, expected: 0, expectErr: true},
		{name: "bad patch", versionJSON: `{"VERSION":"4.1.x"}`, expected: 0, expectErr: true},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			test.Parallel()

			actual, err := parseSenzingVersion(testCase.versionJSON)
			if testCase.expectErr {
				require.Error(test, err)

				return
			}

			require.NoError(test, err)
			require.Equal(test, testCase.expected, actual)
		})
	}
}
