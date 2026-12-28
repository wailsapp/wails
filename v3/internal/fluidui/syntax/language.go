// Package syntax implements lexical source highlighting without external
// dependencies. It accepts incomplete source while users type; it is not a
// parser, type checker, or language server.
package syntax

import (
	"strings"

	language "github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// Language is the public name for a highlighter; this package does the scanning.
type Language = language.Language

const (
	Plain      = language.Plain
	Go         = language.Go
	JSON       = language.JSON
	JavaScript = language.JavaScript
	TypeScript = language.TypeScript
	Python     = language.Python
	Shell      = language.Shell
	SQL        = language.SQL
	Diff       = language.Diff
)

type Kind uint8

const (
	Keyword Kind = iota + 1
	String
	Number
	Comment
	Operator
	Function
	Property
	Variable
	// Inserted, Deleted, Heading and Section are the lines of a diff: added,
	// removed, a file header and a hunk header.
	Inserted
	Deleted
	Heading
	Section
)

// Span addresses a half-open byte range in UTF-8 source. Unmarked bytes retain
// the default foreground. Token boundaries never split valid UTF-8 sequences.
type Span struct {
	Start, End int
	Kind       Kind
}

func keywordWords(language Language) string {
	words := ""
	switch language {
	case Go:
		words = " break default func interface select case defer go map struct chan else goto package switch const fallthrough if range type continue for import return var true false nil iota "
	case JSON:
		words = " true false null "
	case JavaScript, TypeScript:
		words = " async await break case catch class const continue debugger default delete do else export extends false finally for from function get if import in instanceof let new null of return set static super switch this throw true try typeof undefined var void while with yield as abstract any boolean constructor declare enum implements infer interface is keyof module namespace never number override private protected public readonly require satisfies string symbol type unknown asserts "
	case Python:
		words = " False None True and as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield match case "
	case Shell:
		words = " if then else elif fi case esac for while until do done in function select time coproc export local readonly declare typeset return break continue source "
	case SQL:
		words = " select from where join left right full inner outer cross on as distinct all union intersect except order by asc desc group having limit offset with recursive over partition rows range between preceding following current row case when then else end null true false is not and or in exists like glob escape collate insert into values update set delete returning create alter drop table view index trigger primary foreign key references unique check default constraint if begin commit rollback transaction explain query plan pragma analyze vacuum attach detach database replace conflict do nothing filter window cast integer real text blob boolean numeric nulls first last "
	}
	return words
}

var keywordSets = func() map[Language]map[string]struct{} {
	sets := make(map[Language]map[string]struct{})
	for _, language := range []Language{Go, JSON, JavaScript, TypeScript, Python, Shell, SQL} {
		words := make(map[string]struct{})
		for _, word := range strings.Fields(keywordWords(language)) {
			words[word] = struct{}{}
		}
		sets[language] = words
	}
	return sets
}()

func keyword(language Language, word string) bool {
	_, ok := keywordSets[language][word]
	return ok
}
