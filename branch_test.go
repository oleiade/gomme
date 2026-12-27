package gomme

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAlternative(t *testing.T) {
	t.Parallel()

	type args struct {
		p Parser[string, string]
	}
	testCases := []struct {
		name          string
		args          args
		input         string
		wantErr       bool
		wantOutput    string
		wantRemaining string
	}{
		{
			name:  "head matching parser should succeed",
			input: "123",
			args: args{
				p: Alternative(Digit1[string](), Alpha0[string]()),
			},
			wantErr:       false,
			wantOutput:    "123",
			wantRemaining: "",
		},
		{
			name:  caseMatchingParserSucceeds,
			input: "1",
			args: args{
				p: Alternative(Digit1[string](), Alpha0[string]()),
			},
			wantErr:       false,
			wantOutput:    "1",
			wantRemaining: "",
		},
		{
			name:  "no matching parser should fail",
			input: "$%^*",
			args: args{
				p: Alternative(Digit1[string](), Alpha1[string]()),
			},
			wantErr:       true,
			wantOutput:    "",
			wantRemaining: "$%^*",
		},
		{
			name:  caseEmptyInputFails,
			input: "",
			args: args{
				p: Alternative(Digit1[string](), Alpha1[string]()),
			},
			wantErr:       true,
			wantOutput:    "",
			wantRemaining: "",
		},
	}
	for _, tc := range testCases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			gotResult := tc.args.p(tc.input)
			if (gotResult.Err != nil) != tc.wantErr {
				t.Errorf("got error %v, want error %v", gotResult.Err, tc.wantErr)
			}

			// testify makes it easier comparing slices
			assert.Equal(t,
				tc.wantOutput, gotResult.Output,
				"got output %v, want output %v", gotResult.Output, tc.wantOutput,
			)

			if gotResult.Remaining != tc.wantRemaining {
				t.Errorf("got remaining %v, want remaining %v", gotResult.Remaining, tc.wantRemaining)
			}
		})
	}
}

func TestAlternativeStopsOnFatalError(t *testing.T) {
	t.Parallel()

	fatal := &Error[string]{Input: "bc", Err: errors.New("invalid token")}
	fail := func(string) Result[string, string] {
		return Failure[string, string](fatal, "bc")
	}

	// The first parser misses, but the third would succeed if tried.
	result := Alternative(Digit1[string](), fail, Alpha1[string]())("abc")
	assert.Same(t, fatal, result.Err)
	assert.Equal(t, "bc", result.Remaining)
}

func BenchmarkAlternative(b *testing.B) {
	p := Alternative(Digit1[string](), Alpha1[string]())

	for i := 0; i < b.N; i++ {
		p("123")
	}
}
