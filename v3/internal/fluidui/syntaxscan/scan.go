// Package syntaxscan contains allocation-free byte scanning for the lexer.
package syntaxscan

// indexAnyGo is the portable oracle for the assembly implementation. It returns
// len(s) when no delimiter occurs; neither implementation reads beyond s.
func indexAnyGo(s string, a, b, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == a || s[i] == b || s[i] == c {
			return i
		}
	}
	return len(s)
}
