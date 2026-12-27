package commands

import (
	"context"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// EditDataLinkOptions names a link object.
type EditDataLinkOptions struct {
	Name string `name:"name" description:"The link object's data file name, such as enrolment. Defaults to the two objects' names joined"`
}

// EditDataLink makes a link object between two objects, through which a record of
// either picks many of the other.
func EditDataLink(options *EditDataLinkOptions, from, to string) error {
	return editDataCommand(func() (viewgen.Change, error) { return newLink(".", options.Name, from, to) })
}

func newLink(root, name, from, to string) (viewgen.Change, error) {
	return viewgen.NewLink(filepath.Join(root, viewsDirectory), name, from, to)
}

type mcpDataLinkInput struct {
	mcpAuthInput
	Path string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	From string `json:"from" jsonschema:"One object to link, such as student"`
	To   string `json:"to" jsonschema:"The other, such as course"`
	Name string `json:"name,omitempty" jsonschema:"The link object's data file name, such as enrolment. Defaults to the two names joined: student-course"`
}

const dataLinkHelp = " A record of either then picks many of the other: a data-source of students registers students.picks.<link>, the courses the record being edited picks as keys, comma-separated, and students.picks.<link>.options, the courses there are. Bind a toggle-group with multiple: true to them, value two-way and items one-way, inside the form that saves the student. Saving the student keeps one link record per course picked. Add what the link says of itself, such as a grade, with wails_data_add_field."

func (s *mcpServer) addDataLinkTool(server *mcp.Server, additive *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_add_link", Description: "Make a link object between two data objects, for many-to-many: a data file with a reference to each, as an enrolment links students and courses." + dataLinkHelp + dataChangeHelp, Annotations: additive}, s.dataAddLink)
}

func (s *mcpServer) dataAddLink(_ context.Context, _ *mcp.CallToolRequest, in mcpDataLinkInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) { return newLink(root, in.Name, in.From, in.To) })
}
