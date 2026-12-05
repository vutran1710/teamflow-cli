package core

import (
	"strings"
	"testing"

	"github.com/vutran1710/teamflow-cli/internal/protocol"
)

func typedSignal(kind protocol.SignalKind, body protocol.SignalBody, state protocol.SignalState) protocol.StoredSignal {
	sig := protocol.NewSignal()
	sig.ID, sig.Kind, sig.Title, sig.Body = "sg_q", kind, "Which carrier?", body
	st := protocol.NewStoredSignal()
	st.Signal, st.State, st.ChainVersion = sig, state, 1
	return st
}

func TestTypedSignalText(t *testing.T) {
	one := int64(1)
	for _, tc := range []struct {
		name string
		st   protocol.StoredSignal
		want []string
	}{
		{"yes/no", typedSignal(protocol.SignalKindQuestion, protocol.QuestionBody{Type: "question.v1", Summary: "s",
			Points: []string{"p"}, Form: protocol.YesNo{Type: "yes_no"}}, protocol.SignalStateAnswered),
			[]string{"QUESTION · ANSWERED", "  Summary: s", "  - p", "  Answer: yes, no, or your own words"}},
		{"choices", typedSignal(protocol.SignalKindQuestion, protocol.QuestionBody{Type: "question.v1", Summary: "s",
			Points: []string{"p"}, Form: protocol.Choices{Type: "choices", Choices: []string{"DHL", "GHN"}}},
			protocol.SignalStateInForce),
			[]string{"  Answer: one of these, or your own words", "  0. DHL", "  1. GHN"}},
		{"a choice", typedSignal(protocol.SignalKindAnswer, protocol.AnswerBody{Type: "answer.v1", Pick: "choice",
			Choice: &one, Text: "cheaper"}, protocol.SignalStateInForce),
			[]string{"  Picked: choice 1", "  > cheaper"}},
		{"own words", typedSignal(protocol.SignalKindAnswer, protocol.AnswerBody{Type: "answer.v1", Pick: "custom",
			Text: "Ask first\nthen decide"}, protocol.SignalStateInForce),
			[]string{"  Picked: own words", "  > Ask first", "  > then decide"}},
	} {
		got := SignalBlock(tc.st, nil, "", nil)
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %q in\n%s", tc.name, w, got)
			}
		}
	}
}
