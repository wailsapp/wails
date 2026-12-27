package viewdoc

import "fmt"

// CheckProject refuses a project the runtime and the editor cannot work on.
func CheckProject(project *Project) error {
	if project == nil {
		return fmt.Errorf("project is nil")
	}
	if project.Version != SchemaVersion {
		return fmt.Errorf("unsupported Constructor schema %d (want %d)", project.Version, SchemaVersion)
	}
	if len(project.Windows) == 0 {
		return fmt.Errorf("project needs at least one window")
	}
	windows := map[string]bool{}
	tree := treeValidator{ids: map[string]bool{}, seen: map[*Node]bool{}}
	for _, w := range project.Windows {
		if w == nil || w.ID == "" || windows[w.ID] {
			return fmt.Errorf("windows need unique nonempty IDs")
		}
		windows[w.ID] = true
		if w.Width <= 0 || w.Height <= 0 {
			return fmt.Errorf("window %q needs positive dimensions", w.ID)
		}
		if w.Root == nil || w.Root.Type != "page" {
			return fmt.Errorf("window %q needs a page root", w.ID)
		}
		tree.singletons = map[string]bool{}
		if err := tree.visit(w.Root, nil, 0); err != nil {
			return err
		}
	}
	return nil
}

type treeValidator struct {
	ids, singletons map[string]bool
	seen            map[*Node]bool
}

func (v *treeValidator) visit(n, parent *Node, depth int) error {
	if n == nil {
		return fmt.Errorf("nil component in tree")
	}
	if depth > 256 || len(v.ids) >= 10000 {
		return fmt.Errorf("component tree exceeds designer limits")
	}
	if v.seen[n] {
		return fmt.Errorf("component tree contains a cycle or shared node")
	}
	v.seen[n] = true
	if n.ID == "" || v.ids[n.ID] {
		return fmt.Errorf("component ID %q is empty or duplicated", n.ID)
	}
	v.ids[n.ID] = true
	if n.Type == "" {
		return fmt.Errorf("component %q has no type", n.ID)
	}
	if err := v.constraints(n, parent); err != nil {
		return err
	}
	for _, child := range n.Children {
		if err := v.visit(child, n, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (v *treeValidator) constraints(n, parent *Node) error {
	spec, known := Component(n.Type)
	if known && spec.Singleton {
		if v.singletons[n.Type] {
			return fmt.Errorf("only one %s is allowed per window", n.Type)
		}
		v.singletons[n.Type] = true
	}
	if parent != nil {
		if spec.RootOnly {
			return fmt.Errorf("%s is only allowed as a window root", n.Type)
		}
		_, parentKnown := Component(parent.Type)
		if known && parentKnown && !CanContain(parent.Type, n.Type) {
			return fmt.Errorf("%s cannot contain %s", parent.Type, n.Type)
		}
	}
	return nil
}

// DesignCheck looks over a whole project for what would make it worse to use without
// stopping it from loading, such as a control a screen reader cannot name. Unlike
// CheckProject it refuses nothing: what it finds is listed, by CheckDesign, for a
// person or an agent to fix. A check reads the project and changes nothing.
type DesignCheck func(project *Project, context *DesignContext) []Problem

// designChecks are the registered checks, in the order they report.
var designChecks []namedDesignCheck

type namedDesignCheck struct {
	name  string
	check DesignCheck
}

// RegisterDesignCheck adds a check that CheckDesign runs, after those registered
// before it. Each check has its own name, and a second check under a name is a
// programming mistake.
func RegisterDesignCheck(name string, check DesignCheck) {
	for _, registered := range designChecks {
		if registered.name == name {
			panic("viewdoc: design check " + name + " is registered twice")
		}
	}
	designChecks = append(designChecks, namedDesignCheck{name, check})
}
