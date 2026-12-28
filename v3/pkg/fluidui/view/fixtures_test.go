package view

const tile = `{
  "version": 1, "events": ["press"], "props": [{"name": "caption", "default": "Total"}],
  "root": {"id": "box", "type": "column", "children": [
    {"id": "caption", "type": "text", "props": {"text": "{caption}"}},
    {"id": "open", "type": "button", "props": {"label": "Open"}, "events": {"click": "{press}"}}]}}`
