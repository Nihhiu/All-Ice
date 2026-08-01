package engine

import "testing"

func TestNormalizeAnswer(t *testing.T) {
    got := normalizeAnswer("  gelo  ", true)
    if got != "gelo" {
        t.Fatalf("expected normalized answer to be 'gelo', got %q", got)
    }
}

func TestMatchesRegexCaseInsensitive(t *testing.T) {
    answer := "CRISTAL"
    pattern := AnswerPattern{Value: "^cristal$", IsRegex: true}

    if !matches(answer, pattern, false) {
        t.Fatalf("expected regex to match answer")
    }
}

func TestMatchesPartialContains(t *testing.T) {
    answer := "a senha parece com frio"
    partial := PartialAnswer{Pattern: "frio", IsRegex: false}

    if !matchesPartial(answer, partial, false) {
        t.Fatalf("expected partial answer to match")
    }
}
