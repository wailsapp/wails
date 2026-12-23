package flow

import (
	"fmt"
	"math"
	"strings"
)

// StraightPathParams are React Flow's getStraightPath arguments.
type StraightPathParams struct {
	SourceX, SourceY float64
	TargetX, TargetY float64
}

// BezierPathParams are React Flow's getBezierPath arguments. Empty positions
// default to Bottom/Top and a zero curvature defaults to 0.25.
type BezierPathParams struct {
	SourceX, SourceY float64
	SourcePosition   Position
	TargetX, TargetY float64
	TargetPosition   Position
	Curvature        float64
}

// SmoothStepPathParams are React Flow's getSmoothStepPath arguments.
type SmoothStepPathParams struct {
	SourceX, SourceY float64
	SourcePosition   Position
	TargetX, TargetY float64
	TargetPosition   Position
	BorderRadius     float64
	Offset           float64
	CenterX, CenterY *float64
	StepPosition     float64
}

// PathResult carries an SVG path and the label point React Flow returns with
// every path helper. OffsetX/OffsetY measure from the source handle to the
// label.
type PathResult struct {
	Path             string
	LabelX, LabelY   float64
	OffsetX, OffsetY float64
	// Points is the sampled polyline the native renderer paints. Curved paths
	// are sampled; straight and stepped paths retain their generated vertices.
	Points []XYPosition
}

// GetStraightPath ports React Flow's getStraightPath.
func GetStraightPath(p StraightPathParams) PathResult {
	x, y, ox, oy := getEdgeCenter(p.SourceX, p.SourceY, p.TargetX, p.TargetY)
	return PathResult{
		Path:   fmt.Sprintf("M %g,%gL %g,%g", p.SourceX, p.SourceY, p.TargetX, p.TargetY),
		LabelX: x, LabelY: y, OffsetX: ox, OffsetY: oy,
		Points: []XYPosition{{p.SourceX, p.SourceY}, {p.TargetX, p.TargetY}},
	}
}

// GetBezierPath ports React Flow's getBezierPath.
func GetBezierPath(p BezierPathParams) PathResult {
	if p.SourcePosition == "" {
		p.SourcePosition = PositionBottom
	}
	if p.TargetPosition == "" {
		p.TargetPosition = PositionTop
	}
	if p.Curvature == 0 {
		p.Curvature = DefaultCurvature
	}
	sourceControlX, sourceControlY := controlWithCurvature(p.SourcePosition, p.SourceX, p.SourceY, p.TargetX, p.TargetY, p.Curvature)
	targetControlX, targetControlY := controlWithCurvature(p.TargetPosition, p.TargetX, p.TargetY, p.SourceX, p.SourceY, p.Curvature)
	labelX, labelY, offsetX, offsetY := bezierCenter(p.SourceX, p.SourceY, p.TargetX, p.TargetY,
		sourceControlX, sourceControlY, targetControlX, targetControlY)
	return PathResult{
		Path: fmt.Sprintf("M%g,%g C%g,%g %g,%g %g,%g",
			p.SourceX, p.SourceY, sourceControlX, sourceControlY, targetControlX, targetControlY, p.TargetX, p.TargetY),
		LabelX: labelX, LabelY: labelY, OffsetX: offsetX, OffsetY: offsetY,
		Points: BezierPoints(XYPosition{p.SourceX, p.SourceY},
			XYPosition{sourceControlX, sourceControlY}, XYPosition{targetControlX, targetControlY},
			XYPosition{p.TargetX, p.TargetY}, 40),
	}
}

// GetSimpleBezierPath is the straight-control variant of the bezier path.
// React Flow draws it with the same control-point geometry as the default
// bezier edge; the distinct type exists for custom edge components.
func GetSimpleBezierPath(p BezierPathParams) PathResult {
	if p.Curvature == 0 {
		p.Curvature = DefaultCurvature
	}
	return GetBezierPath(p)
}

// GetSmoothStepPath ports React Flow's getSmoothStepPath.
func GetSmoothStepPath(p SmoothStepPathParams) PathResult {
	radius := p.BorderRadius
	if radius == 0 {
		radius = DefaultBorderRadius
	}
	return smoothStepPath(p, radius)
}

// GetStepPath is getSmoothStepPath with square corners, React Flow's step edge.
func GetStepPath(p SmoothStepPathParams) PathResult {
	return smoothStepPath(p, 0)
}

func smoothStepPath(p SmoothStepPathParams, borderRadius float64) PathResult {
	points, labelX, labelY, offsetX, offsetY := smoothStepPoints(p)
	path, polyline := steppedPath(points, borderRadius)
	return PathResult{
		Path: path, LabelX: labelX, LabelY: labelY, OffsetX: offsetX, OffsetY: offsetY,
		Points: polyline,
	}
}

// steppedPath is the SVG path and sampled polyline of points joined with rounded
// corners.
func steppedPath(points []XYPosition, borderRadius float64) (string, []XYPosition) {
	var path strings.Builder
	fmt.Fprintf(&path, "M%g %g", points[0].X, points[0].Y)
	if borderRadius < 0 || math.IsNaN(borderRadius) {
		borderRadius = 0
	}
	for i := 1; i < len(points)-1; i++ {
		path.WriteString(bendPath(points[i-1], points[i], points[i+1], borderRadius))
	}
	fmt.Fprintf(&path, "L%g %g", points[len(points)-1].X, points[len(points)-1].Y)
	return path.String(), smoothStepPolyline(points, borderRadius)
}

// pathThrough is the path of an edge with waypoints. Curves and steps run along the
// axis the edge leaves its source on, so they meet each node as it expects.
func pathThrough(edgeType EdgeType, source, target XYPosition, waypoints []XYPosition, sourcePosition Position) PathResult {
	points := make([]XYPosition, 0, len(waypoints)+2)
	points = append(append(append(points, source), waypoints...), target)
	horizontal := sourcePosition == PositionLeft || sourcePosition == PositionRight
	var path string
	var polyline []XYPosition
	switch edgeType {
	case EdgeStraight:
		path, polyline = straightThrough(points)
	case EdgeStep:
		path, polyline = steppedPath(squared(points, horizontal), 0)
	case EdgeSmoothStep:
		path, polyline = steppedPath(squared(points, horizontal), DefaultBorderRadius)
	default:
		path, polyline = curvedThrough(points, horizontal)
	}
	label := polylineMiddle(polyline)
	return PathResult{
		Path: path, LabelX: label.X, LabelY: label.Y,
		OffsetX: math.Abs(label.X - source.X), OffsetY: math.Abs(label.Y - source.Y),
		Points: polyline,
	}
}

func straightThrough(points []XYPosition) (string, []XYPosition) {
	var path strings.Builder
	fmt.Fprintf(&path, "M%g,%g", points[0].X, points[0].Y)
	for _, point := range points[1:] {
		fmt.Fprintf(&path, " L%g,%g", point.X, point.Y)
	}
	return path.String(), points
}

// squared puts a step between neighbouring points that share no axis.
func squared(points []XYPosition, horizontal bool) []XYPosition {
	out := make([]XYPosition, 0, len(points)*2)
	out = append(out, points[0])
	for _, point := range points[1:] {
		last := out[len(out)-1]
		switch {
		case last.X == point.X || last.Y == point.Y:
		case horizontal:
			middle := (last.X + point.X) / 2
			out = append(out, XYPosition{X: middle, Y: last.Y}, XYPosition{X: middle, Y: point.Y})
		default:
			middle := (last.Y + point.Y) / 2
			out = append(out, XYPosition{X: last.X, Y: middle}, XYPosition{X: point.X, Y: middle})
		}
		out = append(out, point)
	}
	return out
}

// curvedThrough joins points with lines where they share an axis, and otherwise with
// curves that start and end along the axis of the flow, so straight runs stay straight.
func curvedThrough(points []XYPosition, horizontal bool) (string, []XYPosition) {
	var path strings.Builder
	fmt.Fprintf(&path, "M%g,%g", points[0].X, points[0].Y)
	polyline := []XYPosition{points[0]}
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if a.X == b.X || a.Y == b.Y {
			fmt.Fprintf(&path, " L%g,%g", b.X, b.Y)
			polyline = append(polyline, b)
			continue
		}
		first, second := XYPosition{X: (a.X + b.X) / 2, Y: a.Y}, XYPosition{X: (a.X + b.X) / 2, Y: b.Y}
		if !horizontal {
			first, second = XYPosition{X: a.X, Y: (a.Y + b.Y) / 2}, XYPosition{X: b.X, Y: (a.Y + b.Y) / 2}
		}
		fmt.Fprintf(&path, " C%g,%g %g,%g %g,%g", first.X, first.Y, second.X, second.Y, b.X, b.Y)
		polyline = append(polyline, BezierPoints(a, first, second, b, 24)[1:]...)
	}
	return path.String(), polyline
}

// polylineMiddle is the point halfway along a polyline.
func polylineMiddle(points []XYPosition) XYPosition {
	length := 0.
	for i := 1; i < len(points); i++ {
		length += distance(points[i-1], points[i])
	}
	left := length / 2
	for i := 1; i < len(points); i++ {
		step := distance(points[i-1], points[i])
		if step >= left && step > 0 {
			t := left / step
			return XYPosition{X: points[i-1].X + (points[i].X-points[i-1].X)*t, Y: points[i-1].Y + (points[i].Y-points[i-1].Y)*t}
		}
		left -= step
	}
	return points[len(points)-1]
}

// PathForEdge returns the geometry for an edge attached to two handle points.
func PathForEdge(edgeType EdgeType, source, target XYPosition, sourcePosition, targetPosition Position, style EdgeStyle) PathResult {
	switch edgeType {
	case EdgeStraight:
		return GetStraightPath(StraightPathParams{SourceX: source.X, SourceY: source.Y, TargetX: target.X, TargetY: target.Y})
	case EdgeStep:
		return GetStepPath(SmoothStepPathParams{SourceX: source.X, SourceY: source.Y, SourcePosition: sourcePosition, TargetX: target.X, TargetY: target.Y, TargetPosition: targetPosition})
	case EdgeSmoothStep:
		return GetSmoothStepPath(SmoothStepPathParams{SourceX: source.X, SourceY: source.Y, SourcePosition: sourcePosition, TargetX: target.X, TargetY: target.Y, TargetPosition: targetPosition})
	case EdgeSimpleBezier:
		return GetSimpleBezierPath(BezierPathParams{SourceX: source.X, SourceY: source.Y, SourcePosition: sourcePosition, TargetX: target.X, TargetY: target.Y, TargetPosition: targetPosition})
	default:
		return GetBezierPath(BezierPathParams{SourceX: source.X, SourceY: source.Y, SourcePosition: sourcePosition, TargetX: target.X, TargetY: target.Y, TargetPosition: targetPosition})
	}
}

func getEdgeCenter(sourceX, sourceY, targetX, targetY float64) (x, y, offX, offY float64) {
	offX = math.Abs(targetX-sourceX) / 2
	if targetX < sourceX {
		x = targetX + offX
	} else {
		x = targetX - offX
	}
	offY = math.Abs(targetY-sourceY) / 2
	if targetY < sourceY {
		y = targetY + offY
	} else {
		y = targetY - offY
	}
	return
}

func calculateControlOffset(distance, curvature float64) float64 {
	if distance >= 0 {
		return .5 * distance
	}
	return curvature * 25 * math.Sqrt(-distance)
}

func controlWithCurvature(position Position, x1, y1, x2, y2, curvature float64) (float64, float64) {
	switch position {
	case PositionLeft:
		return x1 - calculateControlOffset(x1-x2, curvature), y1
	case PositionRight:
		return x1 + calculateControlOffset(x2-x1, curvature), y1
	case PositionTop:
		return x1, y1 - calculateControlOffset(y1-y2, curvature)
	default:
		return x1, y1 + calculateControlOffset(y2-y1, curvature)
	}
}

func bezierCenter(sourceX, sourceY, targetX, targetY, sourceControlX, sourceControlY, targetControlX, targetControlY float64) (x, y, offX, offY float64) {
	x = sourceX*.125 + sourceControlX*.375 + targetControlX*.375 + targetX*.125
	y = sourceY*.125 + sourceControlY*.375 + targetControlY*.375 + targetY*.125
	return x, y, math.Abs(x - sourceX), math.Abs(y - sourceY)
}

// BezierPoints samples a cubic bezier curve into a polyline. The result
// includes both endpoints. Segments is clamped to 4..256.
func BezierPoints(start, control1, control2, end XYPosition, segments int) []XYPosition {
	segments = clampInt(segments, 4, 256)
	points := make([]XYPosition, 0, segments+1)
	for i := 0; i <= segments; i++ {
		t := float64(i) / float64(segments)
		u := 1 - t
		x := u*u*u*start.X + 3*u*u*t*control1.X + 3*u*t*t*control2.X + t*t*t*end.X
		y := u*u*u*start.Y + 3*u*u*t*control1.Y + 3*u*t*t*control2.Y + t*t*t*end.Y
		points = append(points, XYPosition{X: x, Y: y})
	}
	return points
}

// Arrow returns the triangle for a marker at tip pointing along direction.
// Length and width are in the same units as the points. A zero direction
// points right.
func Arrow(tip, direction XYPosition, length, width float64) []XYPosition {
	if length <= 0 {
		length = 12
	}
	if width <= 0 {
		width = length * .75
	}
	dx, dy := direction.X, direction.Y
	norm := math.Hypot(dx, dy)
	if norm < 1e-9 {
		dx, dy, norm = 1, 0, 1
	}
	ux, uy := dx/norm, dy/norm
	baseX, baseY := tip.X-ux*length, tip.Y-uy*length
	half := width / 2
	return []XYPosition{
		{X: tip.X, Y: tip.Y},
		{X: baseX - uy*half, Y: baseY + ux*half},
		{X: baseX + uy*half, Y: baseY - ux*half},
	}
}

func handleDirections(position Position) XYPosition {
	switch position {
	case PositionLeft:
		return XYPosition{X: -1}
	case PositionRight:
		return XYPosition{X: 1}
	case PositionTop:
		return XYPosition{Y: -1}
	default:
		return XYPosition{Y: 1}
	}
}

func directionFromSource(source XYPosition, sourcePosition Position, target XYPosition) XYPosition {
	if sourcePosition == PositionLeft || sourcePosition == PositionRight {
		if source.X < target.X {
			return XYPosition{X: 1}
		}
		return XYPosition{X: -1}
	}
	if source.Y < target.Y {
		return XYPosition{Y: 1}
	}
	return XYPosition{Y: -1}
}

func smoothStepPoints(p SmoothStepPathParams) ([]XYPosition, float64, float64, float64, float64) {
	if p.SourcePosition == "" {
		p.SourcePosition = PositionBottom
	}
	if p.TargetPosition == "" {
		p.TargetPosition = PositionTop
	}
	if p.Offset == 0 {
		p.Offset = DefaultEdgeOffset
	}
	if p.StepPosition == 0 {
		p.StepPosition = DefaultStepPosition
	}
	source := XYPosition{X: p.SourceX, Y: p.SourceY}
	target := XYPosition{X: p.TargetX, Y: p.TargetY}
	sourceDir := handleDirections(p.SourcePosition)
	targetDir := handleDirections(p.TargetPosition)
	sourceGapped := XYPosition{X: source.X + sourceDir.X*p.Offset, Y: source.Y + sourceDir.Y*p.Offset}
	targetGapped := XYPosition{X: target.X + targetDir.X*p.Offset, Y: target.Y + targetDir.Y*p.Offset}
	dir := directionFromSource(sourceGapped, p.SourcePosition, targetGapped)
	var dirAccessor int // 0 = x, 1 = y
	if dir.X != 0 {
		dirAccessor = 0
	} else {
		dirAccessor = 1
	}
	access := func(p XYPosition) float64 {
		if dirAccessor == 0 {
			return p.X
		}
		return p.Y
	}
	currDir := access(dir)
	sourceGapOffset := XYPosition{}
	targetGapOffset := XYPosition{}
	var points []XYPosition
	var centerX, centerY float64
	if access(sourceDir)*access(targetDir) == -1 {
		if dirAccessor == 0 {
			if p.CenterX != nil {
				centerX = *p.CenterX
			} else {
				centerX = sourceGapped.X + (targetGapped.X-sourceGapped.X)*p.StepPosition
			}
			if p.CenterY != nil {
				centerY = *p.CenterY
			} else {
				centerY = (sourceGapped.Y + targetGapped.Y) / 2
			}
		} else {
			if p.CenterX != nil {
				centerX = *p.CenterX
			} else {
				centerX = (sourceGapped.X + targetGapped.X) / 2
			}
			if p.CenterY != nil {
				centerY = *p.CenterY
			} else {
				centerY = sourceGapped.Y + (targetGapped.Y-sourceGapped.Y)*p.StepPosition
			}
		}
		verticalSplit := []XYPosition{{X: centerX, Y: sourceGapped.Y}, {X: centerX, Y: targetGapped.Y}}
		horizontalSplit := []XYPosition{{X: sourceGapped.X, Y: centerY}, {X: targetGapped.X, Y: centerY}}
		if access(sourceDir) == currDir {
			if dirAccessor == 0 {
				points = verticalSplit
			} else {
				points = horizontalSplit
			}
		} else {
			if dirAccessor == 0 {
				points = horizontalSplit
			} else {
				points = verticalSplit
			}
		}
	} else {
		sourceTarget := []XYPosition{{X: sourceGapped.X, Y: targetGapped.Y}}
		targetSource := []XYPosition{{X: targetGapped.X, Y: sourceGapped.Y}}
		if dirAccessor == 0 {
			if sourceDir.X == currDir {
				points = targetSource
			} else {
				points = sourceTarget
			}
		} else {
			if sourceDir.Y == currDir {
				points = sourceTarget
			} else {
				points = targetSource
			}
		}
		if p.SourcePosition == p.TargetPosition {
			diff := math.Abs(access(source) - access(target))
			if diff <= p.Offset {
				gapOffset := math.Min(p.Offset-1, p.Offset-diff)
				if access(sourceDir) == currDir {
					if access(sourceGapped) > access(source) {
						sourceGapOffset = offsetByAccess(dirAccessor, -gapOffset)
					} else {
						sourceGapOffset = offsetByAccess(dirAccessor, gapOffset)
					}
				} else {
					if access(targetGapped) > access(target) {
						targetGapOffset = offsetByAccess(dirAccessor, -gapOffset)
					} else {
						targetGapOffset = offsetByAccess(dirAccessor, gapOffset)
					}
				}
			}
		}
		if p.SourcePosition != p.TargetPosition {
			opposite := 1 - dirAccessor
			isSameDir := accessOf(sourceDir, dirAccessor) == accessOf(targetDir, opposite)
			sourceGtTargetOppo := accessOf(sourceGapped, opposite) > accessOf(targetGapped, opposite)
			sourceLtTargetOppo := accessOf(sourceGapped, opposite) < accessOf(targetGapped, opposite)
			flipSourceTarget :=
				(accessOf(sourceDir, dirAccessor) == 1 && ((!isSameDir && sourceGtTargetOppo) || (isSameDir && sourceLtTargetOppo))) ||
					(accessOf(sourceDir, dirAccessor) != 1 && ((!isSameDir && sourceLtTargetOppo) || (isSameDir && sourceGtTargetOppo)))
			if flipSourceTarget {
				if dirAccessor == 0 {
					points = sourceTarget
				} else {
					points = targetSource
				}
			}
		}
		sourceGapPoint := XYPosition{X: sourceGapped.X + sourceGapOffset.X, Y: sourceGapped.Y + sourceGapOffset.Y}
		targetGapPoint := XYPosition{X: targetGapped.X + targetGapOffset.X, Y: targetGapped.Y + targetGapOffset.Y}
		first := points[0]
		maxXDistance := math.Max(math.Abs(sourceGapPoint.X-first.X), math.Abs(targetGapPoint.X-first.X))
		maxYDistance := math.Max(math.Abs(sourceGapPoint.Y-first.Y), math.Abs(targetGapPoint.Y-first.Y))
		if maxXDistance >= maxYDistance {
			centerX = (sourceGapPoint.X + targetGapPoint.X) / 2
			centerY = first.Y
		} else {
			centerX = first.X
			centerY = (sourceGapPoint.Y + targetGapPoint.Y) / 2
		}
	}
	gappedSource := XYPosition{X: sourceGapped.X + sourceGapOffset.X, Y: sourceGapped.Y + sourceGapOffset.Y}
	gappedTarget := XYPosition{X: targetGapped.X + targetGapOffset.X, Y: targetGapped.Y + targetGapOffset.Y}
	pathPoints := []XYPosition{source}
	if len(points) == 0 || gappedSource != points[0] {
		pathPoints = append(pathPoints, gappedSource)
	}
	pathPoints = append(pathPoints, points...)
	last := points[len(points)-1]
	if gappedTarget != last {
		pathPoints = append(pathPoints, gappedTarget)
	}
	pathPoints = append(pathPoints, target)
	offX, offY := math.Abs(target.X-source.X)/2, math.Abs(target.Y-source.Y)/2
	return pathPoints, centerX, centerY, offX, offY
}

func accessOf(p XYPosition, axis int) float64 {
	if axis == 0 {
		return p.X
	}
	return p.Y
}

func offsetByAccess(axis int, value float64) XYPosition {
	if axis == 0 {
		return XYPosition{X: value}
	}
	return XYPosition{Y: value}
}

func bendPath(a, b, c XYPosition, size float64) string {
	bendSize := math.Min(math.Min(distance(a, b)/2, distance(b, c)/2), size)
	x, y := b.X, b.Y
	if bendSize <= 0 || a.X == x && x == c.X || a.Y == y && y == c.Y {
		return fmt.Sprintf("L%g %g", x, y)
	}
	if a.Y == y {
		xDir, yDir := 1.0, -1.0
		if a.X < c.X {
			xDir = -1
		}
		if a.Y < c.Y {
			yDir = 1
		}
		return fmt.Sprintf("L %g,%gQ %g,%g %g,%g", x+bendSize*xDir, y, x, y, x, y+bendSize*yDir)
	}
	xDir, yDir := -1.0, 1.0
	if a.X < c.X {
		xDir = 1
	}
	if a.Y < c.Y {
		yDir = -1
	}
	return fmt.Sprintf("L %g,%gQ %g,%g %g,%g", x, y+bendSize*yDir, x, y, x+bendSize*xDir, y)
}

// smoothStepPolyline turns the stepped path into a polyline with the rounded
// corners sampled. The SVG path uses quadratic curves for the same corners;
// the native renderer draws this polyline.
func smoothStepPolyline(points []XYPosition, radius float64) []XYPosition {
	if len(points) < 2 {
		return points
	}
	out := make([]XYPosition, 0, len(points)*4)
	out = append(out, points[0])
	for i := 1; i < len(points)-1; i++ {
		a, b, c := points[i-1], points[i], points[i+1]
		if radius <= 0 || a.X == b.X && b.X == c.X || a.Y == b.Y && b.Y == c.Y {
			out = append(out, b)
			continue
		}
		bendSize := math.Min(math.Min(distance(a, b)/2, distance(b, c)/2), radius)
		var start, end XYPosition
		if a.Y == b.Y {
			xDir, yDir := 1.0, -1.0
			if a.X < c.X {
				xDir = -1
			}
			if a.Y < c.Y {
				yDir = 1
			}
			start = XYPosition{X: b.X + bendSize*xDir, Y: b.Y}
			end = XYPosition{X: b.X, Y: b.Y + bendSize*yDir}
		} else {
			xDir, yDir := -1.0, 1.0
			if a.X < c.X {
				xDir = 1
			}
			if a.Y < c.Y {
				yDir = -1
			}
			start = XYPosition{X: b.X, Y: b.Y + bendSize*yDir}
			end = XYPosition{X: b.X + bendSize*xDir, Y: b.Y}
		}
		out = append(out, start)
		for step := 1; step <= 8; step++ {
			t := float64(step) / 8
			u := 1 - t
			out = append(out, XYPosition{
				X: u*u*start.X + 2*u*t*b.X + t*t*end.X,
				Y: u*u*start.Y + 2*u*t*b.Y + t*t*end.Y,
			})
		}
	}
	out = append(out, points[len(points)-1])
	return out
}

func distance(a, b XYPosition) float64 { return math.Hypot(b.X-a.X, b.Y-a.Y) }

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
