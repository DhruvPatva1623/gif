package guard

import "regexp"

// Secret redaction patterns are shared by the policy plane (tool output that
// is returned to the model) and the run store (transcripts on disk). Keeping
// one definition means a value that is redacted in the transcript cannot leak
// through a tool result.
var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bsk-[A-Za-z0-9_-]{8,}\b`),
	regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
	regexp.MustCompile(`(?i)\bBearer\s+\S+`),
	regexp.MustCompile(`(?i)(api[_-]?key|password|passwd|secret|token)\s*[:=]\s*\S+`),
}

// RedactString replaces credential-shaped values in s with ***redacted***.
// It is deliberately conservative: false negatives are still possible for
// arbitrary secret formats, but common key/value and bearer patterns are
// removed before content crosses into the model context or the transcripts.
func RedactString(s string) string {
	for _, re := range secretPatterns {
		s = re.ReplaceAllString(s, "***redacted***")
	}
	return s
}
