// Shared native input/textarea probes. Public Go offsets count runes; DOM offsets
// count UTF-16 code units. Preserve explicit selections, including reverse ones.
export async function resetNativeTextSelection(field, {text, anchor, caret = anchor}) {
  await field.evaluate((node, {text, anchor, caret}) => {
    node.value = text
    node.focus()
    const utf16 = rune => [...text].slice(0, rune).join('').length
    node.setSelectionRange(utf16(Math.min(anchor, caret)), utf16(Math.max(anchor, caret)),
      anchor > caret ? 'backward' : 'forward')
    window.lastBeforeInput = null
  }, {text, anchor, caret})
}

export async function readNativeTextSelection(field) {
  return field.evaluate(node => {
    const start = [...node.value.slice(0, node.selectionStart)].length
    const end = [...node.value.slice(0, node.selectionEnd)].length
    return {text:node.value, anchor:node.selectionDirection === 'backward' ? end : start,
      caret:node.selectionDirection === 'backward' ? start : end,
      utf16:{start:node.selectionStart, end:node.selectionEnd, direction:node.selectionDirection},
      beforeInput:window.lastBeforeInput}
  })
}
