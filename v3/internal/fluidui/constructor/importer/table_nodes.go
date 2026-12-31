package importer

import "github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"

// boundProps are the properties a node the Data converter bound to a data-source's
// rows takes from what read its database table: a table's sorting, filters, formats,
// highlights and row buttons, and a chart's x, buckets and where, as they are.
// viewdoc.TableViewProps and ChartViewProps list them. Nil is a node not bound.
func boundProps(n *viewdoc.Node) []string {
	if !rowsBound(n) {
		return nil
	}
	switch n.Type {
	case "table":
		return viewdoc.TableViewProps
	case "chart":
		return viewdoc.ChartViewProps
	case "stat":
		return viewdoc.StatViewProps
	}
	return nil
}

// rowsBound reports whether a node's rows are bound to a data-source's.
func rowsBound(n *viewdoc.Node) bool {
	specs, err := n.Bindings()
	return err == nil && specs["rows"].Source != ""
}
