// Copyright 2026 The fluidui Authors
// SPDX-License-Identifier: Apache-2.0

package fontscan

import (
	"errors"
	"io"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/language"
)

func fluidUIFontFixture(t *testing.T, path string) (*font.Font, Footprint) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	face, err := font.ParseTTF(file)
	if err != nil {
		t.Fatal(err)
	}
	fp := newFootprintFromFont(face.Font, Location{File: path}, face.Font.Describe())
	fp.isUserProvided = false
	return face.Font, fp
}

func TestFluidUIFontLoaderPreservesSelection(t *testing.T) {
	latin, latinFP := fluidUIFontFixture(t, "../font/testdata/Roboto-Regular.ttf")
	arabic, arabicFP := fluidUIFontFixture(t, "../font/testdata/Amiri-Regular.ttf")
	parsed := map[Location]*font.Font{latinFP.Location: latin, arabicFP.Location: arabic}
	logger := log.New(io.Discard, "", 0)
	ordinary := NewFontMap(logger)
	nilLoader := NewFontMapWithFontLoader(logger, nil)
	calls := make(map[Location]int)
	shared := NewFontMapWithFontLoader(logger, func(location Location) (*font.Font, error) {
		calls[location]++
		return parsed[location], nil
	})
	for _, fm := range []*FontMap{ordinary, nilLoader, shared} {
		fm.appendFootprints(latinFP, arabicFP)
	}
	for _, query := range []struct {
		families []string
		weight   font.Weight
		script   language.Script
		r        rune
	}{
		{[]string{latinFP.Family, arabicFP.Family}, font.WeightNormal, language.Latin, 'A'},
		{[]string{latinFP.Family, arabicFP.Family}, font.WeightBold, language.Arabic, 'م'},
		{[]string{arabicFP.Family, latinFP.Family}, font.WeightNormal, language.Arabic, 'م'},
		{[]string{arabicFP.Family, latinFP.Family}, font.WeightNormal, language.Latin, 'A'},
	} {
		var want Location
		for i, fm := range []*FontMap{ordinary, nilLoader, shared} {
			fm.SetQuery(Query{Families: query.families, Aspect: font.Aspect{Weight: query.weight}})
			fm.SetScript(query.script)
			face := fm.ResolveFace(query.r)
			if face == nil {
				t.Fatalf("no face for %U", query.r)
			}
			location := fm.FontLocation(face.Font)
			if i == 0 {
				want = location
			} else if location != want {
				t.Fatalf("loader changed %U selection: %+v, want %+v", query.r, location, want)
			}
			if i == 2 && face.Font != parsed[location] {
				t.Fatal("loader result was not reused")
			}
		}
	}
	for location, count := range calls {
		if count != 1 {
			t.Fatalf("cached location %+v loaded %d times", location, count)
		}
	}
}

func TestFluidUIFontLoaderIsolatesFacesAndPassesFullLocation(t *testing.T) {
	parsed, fp := fluidUIFontFixture(t, "../font/testdata/Roboto-Regular.ttf")
	fp.Location = Location{File: "virtual-font.ttf", Index: 7, Instance: 3}
	var locations []Location
	loader := func(location Location) (*font.Font, error) {
		locations = append(locations, location)
		return parsed, nil
	}
	firstMap, secondMap := NewFontMapWithFontLoader(nil, loader), NewFontMapWithFontLoader(nil, loader)
	first, err := firstMap.loadFont(fp)
	if err != nil {
		t.Fatal(err)
	}
	second, err := secondMap.loadFont(fp)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || first.Font != parsed || second.Font != parsed {
		t.Fatal("maps must share only the immutable Font")
	}
	first.SetCoords([]font.VarCoord{123})
	first.SetPpem(18, 36)
	if x, y := second.Ppem(); x != 0 || y != 0 || len(second.Coords()) != 0 {
		t.Fatal("mutable state leaked between font maps")
	}
	if again, err := firstMap.loadFont(fp); err != nil || again != first {
		t.Fatal("per-map face cache was not preserved")
	}
	if !reflect.DeepEqual(locations, []Location{fp.Location, fp.Location}) {
		t.Fatalf("callback locations: %+v", locations)
	}
}

func TestFluidUIFontLoaderRejectsInvalidResultsWithoutCaching(t *testing.T) {
	parsed, fp := fluidUIFontFixture(t, "../font/testdata/Roboto-Regular.ttf")
	failure := errors.New("font loader failure")
	for _, supplied := range []error{failure, nil} {
		fm := NewFontMapWithFontLoader(nil, func(Location) (*font.Font, error) { return nil, supplied })
		face, err := fm.loadFont(fp)
		if face != nil || err == nil || len(fm.faceCache) != 0 || fm.firstFace != nil {
			t.Fatal("failed font loader published a face")
		}
		if supplied != nil && !errors.Is(err, supplied) {
			t.Fatalf("lost loader error: %v", err)
		}
		if supplied == nil && !strings.Contains(err.Error(), "font loader returned nil") {
			t.Fatalf("unclear nil-font error: %v", err)
		}
		fm.AddFace(font.NewFace(parsed), fp.Location, parsed.Describe())
		if face, err := fm.loadFont(fp); err != nil || face == nil {
			t.Fatal("loader overrode a manually added face")
		}
	}
}

func TestFluidUIFontLoaderFailureRetainsCandidateOrder(t *testing.T) {
	parsed, first := fluidUIFontFixture(t, "../font/testdata/Roboto-Regular.ttf")
	first.Family, first.Location.File = "first", "first.ttf"
	second := first
	second.Family, second.Location.File = "second", "second.ttf"
	var calls []Location
	fm := NewFontMapWithFontLoader(log.New(io.Discard, "", 0), func(location Location) (*font.Font, error) {
		calls = append(calls, location)
		if location == first.Location {
			return nil, errors.New("first font unavailable")
		}
		return parsed, nil
	})
	fm.appendFootprints(first, second)
	fm.SetQuery(Query{Families: []string{"first", "second"}})
	fm.SetScript(language.Latin)
	face := fm.ResolveFace('A')
	if face == nil || fm.FontLocation(face.Font) != second.Location {
		t.Fatal("font loading failure did not continue to the next candidate")
	}
	if !reflect.DeepEqual(calls, []Location{first.Location, second.Location}) {
		t.Fatalf("callback changed candidate order: %+v", calls)
	}
}
