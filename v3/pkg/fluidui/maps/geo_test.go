package maps

import (
	"math"
	"testing"
)

func TestProjectionRoundTrip(t *testing.T) {
	points := []LatLng{
		{0, 0}, {48.8566, 2.3522}, {-33.8688, 151.2093},
		{MaxLatitude, 179.9}, {-MaxLatitude, -179.9}, {64.1466, -21.9426},
	}
	for _, point := range points {
		for _, zoom := range []float64{0, 1, 3.5, 12, 19} {
			projected := Project(point, zoom)
			back := Unproject(projected, zoom)
			if math.Abs(back.Lat-point.Lat) > 1e-9 {
				t.Fatalf("latitude round trip %v at zoom %g: %v", point, zoom, back)
			}
			if math.Abs(NormalizeLng(back.Lng-point.Lng)) > 1e-9 {
				t.Fatalf("longitude round trip %v at zoom %g: %v", point, zoom, back)
			}
		}
	}
}

func TestLatLngNormalization(t *testing.T) {
	cases := map[LatLng]LatLng{
		{90, 190}:     {MaxLatitude, -170},
		{-90, -190}:   {-MaxLatitude, 170},
		{10, 540}:     {10, 180 - 360},
		{10, -540}:    {10, 180},
		{10, 360}:     {10, 0},
		{10, -0.0001}: {10, -0.0001},
	}
	for input, want := range cases {
		got := input.Normalized()
		if math.Abs(got.Lat-want.Lat) > 1e-9 || math.Abs(NormalizeLng(got.Lng-want.Lng)) > 1e-9 {
			t.Fatalf("normalize %v = %v, want %v", input, got, want)
		}
	}
	if got := (LatLng{math.NaN(), 10}).Normalized(); got != (LatLng{}) {
		t.Fatalf("non-finite normalises to %v", got)
	}
}

func TestTileCoordinates(t *testing.T) {
	if tile := TileForLatLng(LatLng{}, 0); tile != (TileID{0, 0, 0}) {
		t.Fatalf("zoom 0 tile = %v", tile)
	}
	tile := TileForLatLng(LatLng{Lat: 48.8566, Lng: 2.3522}, 12)
	if !tile.Valid() || tile.Z != 12 {
		t.Fatalf("invalid tile %v", tile)
	}
	bounds := TileBounds(tile)
	if !bounds.Valid() || !bounds.Contains(LatLng{Lat: 48.8566, Lng: 2.3522}) {
		t.Fatalf("tile bounds %+v do not contain Paris", bounds)
	}
	if got := NormalizeTileX(-1, 3); got != 7 {
		t.Fatalf("x wrap = %d", got)
	}
	if got := NormalizeTileX(9, 3); got != 1 {
		t.Fatalf("x wrap = %d", got)
	}
	if (TileID{Z: 3, X: 8}).Valid() {
		t.Fatal("out-of-range tile reported valid")
	}
}

func TestWorldSizeAndProjectionScale(t *testing.T) {
	for _, zoom := range []float64{0, 1, 5.5, 19} {
		size := WorldSize(zoom)
		point := Project(LatLng{Lat: 40, Lng: -73}, zoom)
		if point.X < 0 || point.X > size || point.Y < 0 || point.Y > size {
			t.Fatalf("projected %v outside world at zoom %g (size %g)", point, zoom, size)
		}
	}
}

func TestBoundsCenterAndWidth(t *testing.T) {
	b := Bounds{South: 10, West: 170, North: 20, East: -170}
	if width := b.WidthDegrees(); math.Abs(width-20) > 1e-9 {
		t.Fatalf("crossing width = %g", width)
	}
	center := b.Center()
	if math.Abs(center.Lat-15) > 1e-9 || math.Abs(center.Lng-180) > 1e-9 && math.Abs(center.Lng+180) > 1e-9 {
		t.Fatalf("crossing center = %v", center)
	}
	if !b.Contains(LatLng{Lat: 15, Lng: 175}) || !b.Contains(LatLng{Lat: 15, Lng: -175}) {
		t.Fatal("crossing bounds failed to contain both sides")
	}
	if b.Contains(LatLng{Lat: 15, Lng: 0}) {
		t.Fatal("crossing bounds contained the far side")
	}
}
