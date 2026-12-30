package atspi

import (
	"encoding/xml"
	"math"
	"reflect"
	"slices"
	"strconv"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type accessible struct {
	a    *Adapter
	path dbus.ObjectPath
}
type component struct {
	a    *Adapter
	path dbus.ObjectPath
}
type actionObject struct {
	a    *Adapter
	path dbus.ObjectPath
}
type properties struct {
	a    *Adapter
	path dbus.ObjectPath
}
type application struct{ a *Adapter }
type cache struct{ a *Adapter }
type introspection struct {
	a    *Adapter
	path dbus.ObjectPath
}

const introspectionInterface = "org.freedesktop.DBus.Introspectable"

// Bind methods once for the accessible subtree. Virtual lists replace many
// object paths on every scroll. The published snapshot determines which
// paths and interfaces are available when a client actually makes a call.
func (a *Adapter) exportNodes() error {
	for _, name := range []string{accessibleInterface, componentInterface, selectionInterface, tableInterface, tableCellInterface, textInterface, editableTextInterface, actionInterface, applicationInterface, propertiesInterface, introspectionInterface} {
		methods := a.nodeMethods(name)
		if err := a.conn.ExportSubtreeMethodTable(methods, "/org/a11y/atspi/accessible", name); err != nil {
			return err
		}
	}
	return nil
}

// Replace the Go receiver with the message that godbus supplies for subtree
// calls. The other arguments and replies keep the original method signature.
func (a *Adapter) nodeMethods(name string) map[string]any {
	typ := reflect.TypeOf(a.implementation(rootPath, name))
	methods := make(map[string]any, typ.NumMethod())
	for i := range typ.NumMethod() {
		method := typ.Method(i)
		t := method.Type
		if t.NumOut() == 0 || t.Out(t.NumOut()-1) != reflect.TypeFor[*dbus.Error]() {
			continue
		}
		in := make([]reflect.Type, t.NumIn())
		in[0] = reflect.TypeFor[dbus.Message]()
		for j := 1; j < len(in); j++ {
			in[j] = t.In(j)
		}
		out := make([]reflect.Type, t.NumOut())
		for j := range out {
			out[j] = t.Out(j)
		}
		methods[method.Name] = reflect.MakeFunc(reflect.FuncOf(in, out, false), func(args []reflect.Value) []reflect.Value {
			msg := args[0].Interface().(dbus.Message)
			path, _ := msg.Headers[dbus.FieldPath].Value().(dbus.ObjectPath)
			if err := a.checkInterface(path, name); err != nil {
				results := make([]reflect.Value, len(out))
				for j, typ := range out {
					results[j] = reflect.Zero(typ)
				}
				results[len(results)-1] = reflect.ValueOf(err)
				return results
			}
			args[0] = reflect.ValueOf(a.implementation(path, name))
			return method.Func.Call(args)
		}).Interface()
	}
	return methods
}

func (a *Adapter) checkInterface(path dbus.ObjectPath, name string) *dbus.Error {
	a.mu.RLock()
	defer a.mu.RUnlock()
	e, err := a.lookup(path)
	if err != nil {
		return err
	}
	if name != propertiesInterface && name != introspectionInterface && !slices.Contains(interfaces(path, e), name) {
		return &dbus.ErrMsgUnknownInterface
	}
	return nil
}

func (a *Adapter) implementation(path dbus.ObjectPath, name string) any {
	switch name {
	case accessibleInterface:
		return &accessible{a, path}
	case componentInterface:
		return &component{a, path}
	case selectionInterface:
		return &selectionObject{a, path}
	case tableInterface:
		return &tableObject{a, path}
	case tableCellInterface:
		return &tableCellObject{a, path}
	case textInterface:
		return &textObject{a, path}
	case editableTextInterface:
		return &editableTextObject{a, path}
	case actionInterface:
		return &actionObject{a, path}
	case applicationInterface:
		return &application{a}
	case propertiesInterface:
		return &properties{a, path}
	case introspectionInterface:
		return &introspection{a, path}
	case cacheInterface:
		return &cache{a}
	case valueInterface:
		// Value is exposed through Properties.
		return nil
	}
	return nil
}

func (a *Adapter) exportCache() error {
	if err := a.conn.Export(&cache{a}, cachePath, cacheInterface); err != nil {
		return err
	}
	if err := a.conn.Export(&properties{a, cachePath}, cachePath, propertiesInterface); err != nil {
		return err
	}
	return a.conn.Export(&introspection{a, cachePath}, cachePath, introspectionInterface)
}

func (o *accessible) GetChildAtIndex(index int32) (reference, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return nullReference, err
	}
	if index < 0 || int(index) >= len(e.children) {
		return nullReference, invalidArgument()
	}
	return o.a.ref(e.children[index]), nil
}
func (o *accessible) GetChildren() ([]reference, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return nil, err
	}
	result := make([]reference, 0, len(e.children))
	for _, path := range e.children {
		result = append(result, o.a.ref(path))
	}
	return result, nil
}
func (o *accessible) GetIndexInParent() (int32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	return e.index, err
}

type relation struct {
	Kind    uint32
	Targets []reference
}

func (o *accessible) GetRelationSet() ([]relation, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	_, err := o.a.lookup(o.path)
	return []relation{}, err
}
func (o *accessible) GetRole() (uint32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	return e.role, err
}
func (o *accessible) GetRoleName() (string, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	return e.roleName, err
}
func (o *accessible) GetLocalizedRoleName() (string, *dbus.Error) { return o.GetRoleName() }
func (o *accessible) GetState() ([]uint32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	return entryStates(e), err
}
func (o *accessible) GetAttributes() (map[string]string, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	attributes := map[string]string{}
	if e.node.WidgetID != "" {
		attributes["id"] = e.node.WidgetID
	}
	if e.node.Level > 0 {
		attributes["level"] = strconv.Itoa(e.node.Level)
	}
	if e.node.SetSize > 0 {
		attributes["setsize"] = strconv.Itoa(e.node.SetSize)
	}
	if e.node.PositionInSet > 0 {
		attributes["posinset"] = strconv.Itoa(e.node.PositionInSet)
	}
	if e.node.Modal {
		attributes["modal"] = "true"
	}
	return attributes, err
}
func (o *accessible) GetApplication() (reference, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	_, err := o.a.lookup(o.path)
	return o.a.ref(rootPath), err
}
func (o *accessible) GetInterfaces() ([]string, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	return interfaces(o.path, e), err
}

func (p *properties) values(iface string) (map[string]any, *dbus.Error) {
	a := p.a // Caller holds RLock or Lock.
	if p.path == cachePath {
		if a.closed {
			return nil, dbusError("org.freedesktop.DBus.Error.UnknownObject", "adapter closed")
		}
		if iface == cacheInterface {
			return map[string]any{"version": uint32(1)}, nil
		}
		return nil, unsupported()
	}
	e, err := a.lookup(p.path)
	if err != nil {
		return nil, err
	}
	switch iface {
	case selectionInterface:
		if !selectionContainer(e.node.Role) {
			return nil, unsupported()
		}
		return map[string]any{"version": uint32(1), "NSelectedChildren": int32(len(a.selectedChildren(e)))}, nil
	case tableInterface:
		if !tableRole(e.node.Role) {
			return nil, unsupported()
		}
		selected := int32(0)
		for _, path := range e.children {
			if a.entries[path].node.Role == fluidui.AccessibilityRow && a.entries[path].node.Selected == fluidui.AccessibilityTrue {
				selected++
			}
		}
		return map[string]any{"version": uint32(1), "NRows": int32(e.node.RowCount), "NColumns": int32(e.node.ColumnCount), "Caption": nullReference, "Summary": nullReference, "NSelectedRows": selected, "NSelectedColumns": int32(0)}, nil
	case tableCellInterface:
		if e.node.Role != fluidui.AccessibilityCell {
			return nil, unsupported()
		}
		parent := a.tableParent(p.path)
		table := nullReference
		if parent != "" {
			table = a.ref(parent)
		}
		return map[string]any{"version": uint32(1), "ColumnSpan": int32(1), "RowSpan": int32(1), "Position": struct{ Row, Column int32 }{int32(e.node.RowIndex), int32(e.node.ColumnIndex)}, "Table": table}, nil
	case textInterface:
		if e.node.Text == nil {
			return nil, unsupported()
		}
		return map[string]any{"version": uint32(1), "CharacterCount": int32(e.node.Text.Length()), "CaretOffset": int32(e.node.Text.Caret)}, nil
	case editableTextInterface:
		if e.node.Text == nil || e.node.Text.ReadOnly {
			return nil, unsupported()
		}
		return map[string]any{"version": uint32(1)}, nil
	case accessibleInterface:
		parent := a.ref(e.parent)
		if p.path == rootPath {
			parent = a.desktop
		}
		return map[string]any{"version": uint32(1), "Name": e.node.Name, "Description": e.node.Description,
			"Parent": parent, "ChildCount": int32(len(e.children)), "Locale": a.options.Locale,
			"AccessibleId": e.node.WidgetID, "HelpText": ""}, nil
	case componentInterface:
		return map[string]any{"version": uint32(1)}, nil
	case actionInterface:
		if len(nodeActions(e.node)) == 0 {
			return nil, unsupported()
		}
		return map[string]any{"version": uint32(1), "NActions": int32(len(nodeActions(e.node)))}, nil
	case applicationInterface:
		if p.path != rootPath {
			return nil, unsupported()
		}
		return map[string]any{"ToolkitName": "FluidUI", "Version": "", "ToolkitVersion": "", "AtspiVersion": "2.1", "InterfaceVersion": uint32(1), "Id": a.applicationID}, nil
	case valueInterface:
		if e.node.Range == nil {
			return nil, unsupported()
		}
		return map[string]any{"version": uint32(1), "MinimumValue": e.node.Range.Min, "MaximumValue": e.node.Range.Max,
			"MinimumIncrement": float64(0), "CurrentValue": e.node.Range.Value, "Text": e.node.ValueText}, nil
	default:
		return nil, unsupported()
	}
}
func (p *properties) Get(iface, name string) (dbus.Variant, *dbus.Error) {
	p.a.mu.RLock()
	defer p.a.mu.RUnlock()
	values, err := p.values(iface)
	if err != nil {
		return dbus.Variant{}, err
	}
	value, ok := values[name]
	if !ok {
		return dbus.Variant{}, dbusError("org.freedesktop.DBus.Error.UnknownProperty", "unknown accessibility property")
	}
	return dbus.MakeVariant(value), nil
}
func (p *properties) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	p.a.mu.RLock()
	defer p.a.mu.RUnlock()
	values, err := p.values(iface)
	if err != nil {
		return nil, err
	}
	result := make(map[string]dbus.Variant, len(values))
	for key, value := range values {
		result[key] = dbus.MakeVariant(value)
	}
	return result, nil
}
func (p *properties) Set(iface, name string, value dbus.Variant) *dbus.Error {
	queued := false
	defer func() {
		if queued {
			p.a.wakePending()
		}
	}()
	p.a.mu.Lock()
	defer p.a.mu.Unlock()
	values, err := p.values(iface)
	if err != nil {
		return err
	}
	if _, exists := values[name]; !exists {
		return dbusError("org.freedesktop.DBus.Error.UnknownProperty", "unknown accessibility property")
	}
	if iface == applicationInterface && name == "Id" {
		id, ok := value.Value().(int32)
		if !ok {
			return invalidArgument()
		}
		p.a.applicationID = id
		return nil
	}
	if iface == valueInterface && name == "CurrentValue" {
		v, ok := value.Value().(float64)
		if !ok || !finite(v) {
			return invalidArgument()
		}
		e, err := p.a.lookup(p.path)
		if err != nil {
			return err
		}
		if e.node.Disabled || e.node.Actions&fluidui.AccessibilitySetValue == 0 || v < e.node.Range.Min || v > e.node.Range.Max {
			return unsupported()
		}
		command := fluidui.AccessibilityRequest{ID: e.node.ID, Action: fluidui.AccessibilitySetValue, Value: v}
		select {
		case p.a.pending <- request{id: e.node.ID, action: command.Action, presence: e.presence, command: &command}:
			queued = true
			return nil
		default:
			return unsupported()
		}
	}
	return dbusError("org.freedesktop.DBus.Error.PropertyReadOnly", "accessibility property is read-only")
}

func (o *application) GetLocale(uint32) (string, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	_, err := o.a.lookup(rootPath)
	return o.a.options.Locale, err
}
func (o *application) GetApplicationBusAddress() (string, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	_, err := o.a.lookup(rootPath)
	// Empty means no optional peer-to-peer connection; use the accessibility bus.
	return "", err
}

func actionName(action fluidui.AccessibilityAction) string {
	switch action {
	case fluidui.AccessibilityActivate:
		return "click"
	case fluidui.AccessibilityIncrement:
		return "increment"
	case fluidui.AccessibilityDecrement:
		return "decrement"
	case fluidui.AccessibilitySelect:
		return "select"
	case fluidui.AccessibilityExpand:
		return "expand"
	case fluidui.AccessibilityCollapse:
		return "collapse"
	case fluidui.AccessibilityScrollIntoView:
		return "scroll into view"
	default:
		return ""
	}
}
func (o *actionObject) at(index int32) (fluidui.AccessibilityAction, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return 0, err
	}
	actions := nodeActions(e.node)
	if index < 0 || int(index) >= len(actions) {
		return 0, invalidArgument()
	}
	return actions[index], nil
}
func (o *actionObject) GetName(index int32) (string, *dbus.Error) {
	action, err := o.at(index)
	return actionName(action), err
}
func (o *actionObject) GetLocalizedName(index int32) (string, *dbus.Error) { return o.GetName(index) }
func (o *actionObject) GetDescription(index int32) (string, *dbus.Error)   { return o.GetName(index) }
func (o *actionObject) GetKeyBinding(index int32) (string, *dbus.Error) {
	_, err := o.at(index)
	return "", err
}

type actionInfo struct{ Name, Description, KeyBinding string }

func (o *actionObject) GetActions() ([]actionInfo, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return nil, err
	}
	actions := nodeActions(e.node)
	result := make([]actionInfo, 0, len(actions))
	for _, action := range actions {
		result = append(result, actionInfo{actionName(action), actionName(action), ""})
	}
	return result, nil
}
func (o *actionObject) DoAction(index int32) (bool, *dbus.Error) {
	action, err := o.at(index)
	if err != nil {
		return false, err
	}
	return o.a.enqueue(o.path, action)
}

type rectangle struct{ X, Y, Width, Height int32 }

// extents converts logical bounds into the requested AT-SPI coordinate system.
// Caller holds the adapter read lock; recursive hit testing uses the same tree.
func (o *component) extents(e entry, bounds fluidui.Rect, coord uint32) (rectangle, *dbus.Error) {
	g := o.a.options.Geometry
	x, y := bounds.X*g.Scale, bounds.Y*g.Scale
	switch coord {
	case 0:
		if !g.ScreenCoordinates {
			return rectangle{}, unsupported()
		}
		x += g.X
		y += g.Y
	case 1:
	case 2:
		if parent, ok := o.a.entries[e.parent]; ok {
			x -= parent.node.Bounds.X * g.Scale
			y -= parent.node.Bounds.Y * g.Scale
		}
	default:
		return rectangle{}, invalidArgument()
	}
	left, top := math.Floor(x), math.Floor(y)
	right, bottom := math.Ceil(x+bounds.W*g.Scale), math.Ceil(y+bounds.H*g.Scale)
	if bounds.W == 0 {
		right = left
	}
	if bounds.H == 0 {
		bottom = top
	}
	if !finite(left, top, right, bottom) || left < math.MinInt32 || top < math.MinInt32 || right > math.MaxInt32 || bottom > math.MaxInt32 || right-left > math.MaxInt32 || bottom-top > math.MaxInt32 {
		return rectangle{}, invalidArgument()
	}
	return rectangle{int32(left), int32(top), int32(right - left), int32(bottom - top)}, nil
}
func (o *component) GetExtents(coord uint32) (rectangle, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return rectangle{}, err
	}
	return o.extents(e, e.node.Bounds, coord)
}
func (o *component) GetPosition(coord uint32) (int32, int32, *dbus.Error) {
	r, err := o.GetExtents(coord)
	return r.X, r.Y, err
}
func (o *component) GetSize() (int32, int32, *dbus.Error) {
	r, err := o.GetExtents(1)
	return r.Width, r.Height, err
}
func contains(r rectangle, x, y int32) bool {
	return x >= r.X && y >= r.Y && int64(x) < int64(r.X)+int64(r.Width) && int64(y) < int64(r.Y)+int64(r.Height)
}
func (o *component) Contains(x, y int32, coord uint32) (bool, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return false, err
	}
	r, err := o.extents(e, e.node.VisibleBounds, coord)
	return !e.node.Offscreen && contains(r, x, y), err
}
func (o *component) GetAccessibleAtPoint(x, y int32, coord uint32) (reference, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return nullReference, err
	}
	// Convert the point into window coordinates once; child-parent coordinates
	// have a different origin for each child.
	if _, err = o.extents(e, e.node.Bounds, coord); err != nil {
		return nullReference, err
	}
	g := o.a.options.Geometry
	px, py := float64(x), float64(y)
	if coord == 0 {
		px -= g.X
		py -= g.Y
	}
	if coord == 2 {
		if parent, ok := o.a.entries[e.parent]; ok {
			px += parent.node.Bounds.X * g.Scale
			py += parent.node.Bounds.Y * g.Scale
		}
	}
	var hit func(dbus.ObjectPath) dbus.ObjectPath
	hit = func(path dbus.ObjectPath) dbus.ObjectPath {
		n := o.a.entries[path]
		for i := len(n.children) - 1; i >= 0; i-- {
			if found := hit(n.children[i]); found != "" {
				return found
			}
		}
		b := n.node.VisibleBounds
		if !n.node.Offscreen && px >= b.X*g.Scale && py >= b.Y*g.Scale && px < (b.X+b.W)*g.Scale && py < (b.Y+b.H)*g.Scale {
			return path
		}
		return ""
	}
	if found := hit(o.path); found != "" {
		return o.a.ref(found), nil
	}
	return nullReference, nil
}
func (o *component) GetLayer() (uint32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	_, err := o.a.lookup(o.path)
	if o.path == windowPath {
		return 7, err
	}
	return 3, err
}
func (o *component) GetMDIZOrder() (int16, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	_, err := o.a.lookup(o.path)
	return -1, err
}
func (o *component) GrabFocus() (bool, *dbus.Error) {
	return o.a.enqueue(o.path, fluidui.AccessibilityFocus)
}
func (o *component) unavailable() *dbus.Error {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	if _, err := o.a.lookup(o.path); err != nil {
		return err
	}
	return unsupported()
}
func (o *component) GetAlpha() (float64, *dbus.Error) { return 0, o.unavailable() }
func (o *component) SetExtents(int32, int32, int32, int32, uint32) (bool, *dbus.Error) {
	return false, o.unavailable()
}
func (o *component) SetPosition(int32, int32, uint32) (bool, *dbus.Error) {
	return false, o.unavailable()
}
func (o *component) SetSize(int32, int32) (bool, *dbus.Error) { return false, o.unavailable() }
func (o *component) ScrollTo(uint32) (bool, *dbus.Error)      { return false, o.unavailable() }
func (o *component) ScrollToPoint(uint32, int32, int32) (bool, *dbus.Error) {
	return false, o.unavailable()
}

type cacheItem struct {
	Object, Application, Parent reference
	Index, ChildCount           int32
	Interfaces                  []string
	Name                        string
	Role                        uint32
	Description                 string
	States                      []uint32
}

func (a *Adapter) cacheItem(path dbus.ObjectPath, e entry) cacheItem {
	parent := a.ref(e.parent)
	if path == rootPath {
		parent = a.desktop
	}
	return cacheItem{a.ref(path), a.ref(rootPath), parent, e.index, int32(len(e.children)), interfaces(path, e), e.node.Name, e.role, e.node.Description, entryStates(e)}
}
func (c *cache) GetItems() ([]cacheItem, *dbus.Error) {
	c.a.mu.RLock()
	defer c.a.mu.RUnlock()
	if _, err := c.a.lookup(rootPath); err != nil {
		return nil, err
	}
	result := make([]cacheItem, 0, len(c.a.order))
	for _, path := range c.a.order {
		result = append(result, c.a.cacheItem(path, c.a.entries[path]))
	}
	return result, nil
}

func (o *introspection) Introspect() (string, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	var names []string
	if o.path == cachePath {
		if _, err := o.a.lookup(rootPath); err != nil {
			return "", err
		}
		names = []string{cacheInterface}
	} else {
		e, err := o.a.lookup(o.path)
		if err != nil {
			return "", err
		}
		names = interfaces(o.path, e)
	}
	node := introspect.Node{Name: string(o.path)}
	for _, name := range append(names, propertiesInterface, introspectionInterface) {
		iface := introspect.Interface{Name: name}
		if implementation := o.a.implementation(o.path, name); implementation != nil {
			iface.Methods = introspect.Methods(implementation)
		}
		if values, err := (&properties{o.a, o.path}).values(name); err == nil {
			for key, value := range values {
				access := "read"
				if name == applicationInterface && key == "Id" || name == valueInterface && key == "CurrentValue" {
					access = "readwrite"
				}
				iface.Properties = append(iface.Properties, introspect.Property{Name: key, Type: dbus.SignatureOf(value).String(), Access: access})
			}
			slices.SortFunc(iface.Properties, func(a, b introspect.Property) int {
				if a.Name < b.Name {
					return -1
				}
				if a.Name > b.Name {
					return 1
				}
				return 0
			})
		}
		node.Interfaces = append(node.Interfaces, iface)
	}
	data, err := xml.Marshal(node)
	if err != nil {
		return "", dbus.MakeFailedError(err)
	}
	return string(data), nil
}
