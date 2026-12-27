package viewdoc

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

// catalog.json is generated from leaanthony/constructor at
// f8b9f80491858ea3c444c320d7454f1e5fd83a5c, v3/internal/constructor/catalog.
// It retains every prototype component, property, and containment constraint.
// See CATALOG_LICENSE for the upstream MIT licence.
//
//go:embed catalog.json
var catalogJSON []byte

type PropertySpec struct {
	Key, Label, Type, Group, Help string
	Default                       any
	Options                       []string
	Min, Max, Step                *float64
}

type ComponentSpec struct {
	Type, Label, Category, Icon, Description, DefaultName string
	Container, RootOnly, Singleton                        bool
	AllowedChildren, AllowedParents                       []string
	Props                                                 []PropertySpec
	// Defaults are what a node without a property renders with.
	Defaults map[string]any
	// NewProps are written into a new node, unlike Defaults, which apply to nodes
	// that already exist.
	NewProps     map[string]any
	DefaultStyle map[string]string
	Children     []*Node

	// Runtime means a Wails application can show the component. runtimeUnsupported
	// decides it for the built-in ones.
	Runtime bool `json:"-"`
}

var componentCatalog = rememberProperties(conditionProperties(applyNativeCatalog(readCatalog()))) // conditions_build.go, remembered.go
var componentByType = func() map[string]ComponentSpec {
	index := make(map[string]ComponentSpec, len(componentCatalog))
	for _, spec := range componentCatalog {
		index[spec.Type] = spec
	}
	return index
}()

func readCatalog() []ComponentSpec {
	var raw []struct {
		ComponentSpec
		Props []struct {
			Name, Label, Type, Group, Help string
			Default                        any
			Options                        []struct{ Value string }
			Min, Max, Step                 *float64
		}
	}
	if err := json.Unmarshal(catalogJSON, &raw); err != nil {
		panic(err)
	}
	out := make([]ComponentSpec, len(raw))
	for i, r := range raw {
		out[i] = r.ComponentSpec
		for _, p := range r.Props {
			prop := PropertySpec{Key: p.Name, Label: p.Label, Type: p.Type, Group: p.Group, Help: p.Help, Default: p.Default, Min: p.Min, Max: p.Max, Step: p.Step}
			for _, option := range p.Options {
				prop.Options = append(prop.Options, option.Value)
			}
			out[i].Props = append(out[i].Props, prop)
		}
	}
	return out
}

// Components returns the complete prototype palette. Treat its metadata as
// immutable; NewNode deep-copies defaults for editable instances.
func Components() []ComponentSpec {
	specs := slices.Clone(componentCatalog)
	for _, name := range sortedStringKeys(projectComponents) {
		specs = append(specs, projectComponents[name].Spec())
	}
	return specs
}

func Component(typeName string) (ComponentSpec, bool) {
	if component, ok := projectComponents[typeName]; ok {
		return component.Spec(), true
	}
	spec, found := componentByType[typeName]
	return spec, found
}

func CanContain(parentType, childType string) bool {
	p, pok := Component(parentType)
	c, cok := Component(childType)
	return pok && cok && p.Container && !c.RootOnly &&
		(len(p.AllowedChildren) == 0 || slices.Contains(p.AllowedChildren, childType)) &&
		(len(c.AllowedParents) == 0 || slices.Contains(c.AllowedParents, parentType))
}

func NewNode(typeName, id string) (*Node, error) {
	spec, ok := Component(typeName)
	if !ok {
		return nil, fmt.Errorf("unknown component %q%s", typeName, ComponentTypeHint(typeName))
	}
	if id == "" {
		return nil, fmt.Errorf("component ID is empty")
	}
	n := &Node{ID: id, Type: typeName, Name: spec.DefaultName, Props: spec.Defaults, Style: spec.DefaultStyle, Children: spec.Children}
	data, err := json.Marshal(n)
	if err != nil {
		return nil, err
	}
	var result Node
	if err = json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	if len(spec.NewProps) > 0 && result.Props == nil {
		result.Props = map[string]any{}
	}
	maps.Copy(result.Props, spec.NewProps)
	index := 0
	result.Walk(func(child *Node) bool {
		if child != &result {
			index++
			child.ID = id + "_" + strconv.Itoa(index)
		}
		childSpec, _ := Component(child.Type)
		if child.Name == "" {
			child.Name = childSpec.DefaultName
		}
		if child.Props == nil {
			child.Props = map[string]any{}
		}
		for key, value := range childSpec.Defaults {
			if _, exists := child.Props[key]; !exists {
				child.Props[key] = cloneValue(value)
			}
		}
		return true
	})
	return &result, nil
}

func cloneValue(value any) any {
	data, _ := json.Marshal(value)
	var result any
	_ = json.Unmarshal(data, &result)
	return result
}
