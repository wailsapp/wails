---
title: "Tag input"
description: "A tag input holds a list of short tags. Enter or a comma adds one, Backspace or the remove button deletes one, and a validator can reject a tag with a message."
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="A Topics field with a description under its label and three tags, go, gpu and desktop, each with a remove button, followed by an empty box to add another" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="A Topics field with a description under its label and three tags, go, gpu and desktop, each with a remove button, followed by an empty box to add another" width="588" height="106">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func tagInputExample() fluidui.Element {
	return fluidui.NewFlex("tag-input-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput("topics", fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}
```

## API

### NewTagInput

```go
func NewTagInput(id string, options TagInputOptions) Element
```

NewTagInput edits a list of short values shown as chips. Options.ID is replaced by id. Use Into to reach its \*TagInput.

### TagInputOptions

```go
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}
```

TagInputOptions configures a tokenized text control. Tags are values rather than widget children, so the application owns their meaning. Enter and any configured separator commit the draft; leaving the field commits it too.

Separators defaults to a comma when nil. A non-nil empty slice allows only Enter to commit. Validate runs after trimming, duplicate and MaxTags checks. Duplicate comparison ignores case unless AllowDuplicates is set. All methods and callbacks belong on the UI update goroutine.

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput is a retained tag field. Its chip buttons remove tags with pointer or keyboard activation; the draft input keeps ordinary text editing.

#### Methods

```go
func (t *TagInput) AddTag(value string) error
```

AddTag validates and appends a tag. Invalid values are retained in Errors and reported through OnChange; they never replace the current tags.

```go
func (t *TagInput) Error() error
```

Error returns the most recent validation error, or nil.

```go
func (t *TagInput) Errors() []TagInputError
```

Errors returns a copy of the current validation errors.

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag removes the first exact tag and reports whether it existed.

```go
func (t *TagInput) Root() *Widget
```

Root returns the retained root widget.

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags replaces the accepted tags after validation. It emits OnChange only when the slice actually changes.

```go
func (t *TagInput) Tags() []string
```

Tags returns a copy of the accepted tags in display order.

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput mounts a tag input and returns its controller. Parent and Flex place the root; the field itself grows as chips wrap onto additional rows.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput`, with any name above.
