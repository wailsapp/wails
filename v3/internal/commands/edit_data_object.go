package commands

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// wails3 edit data set-object, and wails_data_set_object, change what Constructor's
// Data tab sets for an object as a whole rather than for one field: the locale its
// numbers and money are written in. They write it through viewgen.ApplyObjectLocale,
// as the tab does.

// EditDataSetObjectOptions are what can change about an object besides its fields.
type EditDataSetObjectOptions struct {
	Locale   string `name:"locale" description:"Write the object's numbers and money in a locale's separators, a BCP 47 tag such as de-DE"`
	NoLocale bool   `name:"no-locale" description:"Take the locale away, so its numbers are written as English writes them"`
}

// locale reads --locale and --no-locale. Neither leaves it as it is, which is no
// change at all.
func (o *EditDataSetObjectOptions) locale() (*string, error) {
	if o.Locale != "" && o.NoLocale {
		return nil, errors.New("give --locale or --no-locale, not both")
	}
	if o.Locale == "" && !o.NoLocale {
		return nil, errors.New("say what changes: --locale <tag> or --no-locale")
	}
	locale := o.Locale
	return &locale, nil
}

// EditDataSetObject changes an object's locale.
func EditDataSetObject(options *EditDataSetObjectOptions, object string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		locale, err := options.locale()
		if err != nil {
			return viewgen.Change{}, err
		}
		return setObject(".", object, locale)
	})
}

// setObject changes what an object sets for itself. A nil locale stays as it is.
func setObject(root, file string, locale *string) (viewgen.Change, error) {
	if locale == nil {
		return viewgen.Change{}, errors.New("say what changes: give a locale, or an empty one to take it away")
	}
	return updateData(root, file, false, func(object *dataobject.Object) error {
		return viewgen.ApplyObjectLocale(object, *locale)
	})
}

type mcpDataSetObjectInput struct {
	mcpAuthInput
	Path   string  `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string  `json:"object" jsonschema:"The data file's name, such as product"`
	Locale *string `json:"locale" jsonschema:"The locale the object's numbers and money are written in, a BCP 47 tag such as de-DE (1.234,50 €) or fr-FR. Empty takes it away, and they are written as English writes them (1,234.50)"`
}

func (s *mcpServer) addDataObjectTools(server *mcp.Server, changing *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_set_object", Description: "Change what a data object sets for itself, as Constructor's Data tab does: the locale its numbers and money are written in, in tables, forms and CSV files." + dataChangeHelp, Annotations: changing}, s.dataSetObject)
}

func (s *mcpServer) dataSetObject(_ context.Context, _ *mcp.CallToolRequest, in mcpDataSetObjectInput) (*mcp.CallToolResult, map[string]any, error) {
	return s.dataChange(in.Token, in.Path, func(root string) (viewgen.Change, error) {
		return setObject(root, in.Object, in.Locale)
	})
}
