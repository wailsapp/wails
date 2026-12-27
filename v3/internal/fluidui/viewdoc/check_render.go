package viewdoc

// The render check lists what compiling each window says: a window that cannot be
// drawn, a property the renderer cannot honour, and the notes about content that
// works with less than it asks for.

// Codes of the render problems.
const (
	CodeRenderFailed   = "render.compile-failed"
	CodeRenderProperty = "render.property"
	CodeRenderNote     = "render.note"
)

func init() { RegisterDesignCheck("render", checkRender) }

func checkRender(project *Project, context *DesignContext) []Problem {
	// Compiled without the host's pictures and options, a window's notes are not the
	// application's: a host that compiles as it shows a window gives its own Compile.
	if context.Options.Compile == nil {
		return nil
	}
	var found []Problem
	for _, w := range project.Windows {
		_, issues, err := context.Compiled(w)
		if err != nil {
			found = append(found, Problem{Code: CodeRenderFailed, Severity: SeverityError, Group: GroupLayout, Window: w.ID, Message: "The window cannot be drawn: " + err.Error()})
			continue
		}
		for _, issue := range issues {
			p := Problem{Code: CodeRenderProperty, Severity: SeverityWarning, Group: GroupLayout, Window: w.ID, Node: issue.NodeID, Property: issue.Property, Message: issue.Message}
			if issue.Note {
				p.Code, p.Severity = CodeRenderNote, SeverityInfo
			}
			found = append(found, p)
		}
	}
	return found
}
