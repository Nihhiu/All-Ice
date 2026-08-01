package engine

import (
    "regexp"
    "strings"
)

func normalizeAnswer(answer string, trimWhitespace bool) string {
    if trimWhitespace {
        return strings.TrimSpace(answer)
    }

    return answer
}

func matches(answer string, pattern AnswerPattern, caseSensitive bool) bool {
    if pattern.IsRegex {
        regexValue := pattern.Value
        if !caseSensitive {
            regexValue = "(?i)" + regexValue
        }

        compiled, err := regexp.Compile(regexValue)
        if err != nil {
            return false
        }

        return compiled.MatchString(answer)
    }

    if !caseSensitive {
        return strings.EqualFold(answer, pattern.Value)
    }

    return answer == pattern.Value
}

func matchesPartial(answer string, partial PartialAnswer, caseSensitive bool) bool {
    if partial.IsRegex {
        regexValue := partial.Pattern
        if !caseSensitive {
            regexValue = "(?i)" + regexValue
        }

        compiled, err := regexp.Compile(regexValue)
        if err != nil {
            return false
        }

        return compiled.MatchString(answer)
    }

    if !caseSensitive {
        return strings.Contains(strings.ToLower(answer), strings.ToLower(partial.Pattern))
    }

    return strings.Contains(answer, partial.Pattern)
}
