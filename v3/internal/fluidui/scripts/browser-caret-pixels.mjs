import assert from 'node:assert/strict';

// This probe uses collapsed preedit at the end of a short, nonempty string in a
// plain field. Scan its captured pixels independently of the DOM input geometry.
export async function assertRenderedCaret(page, field, requested, dark, path) {
  assert.ok(Object.values(requested).every(Number.isFinite), 'IME caret style geometry is missing');
  const clip = { x: Math.floor(field.X + 8), y: Math.floor(field.Y + 4), width: Math.ceil(field.W - 16), height: Math.ceil(field.H - 8) };
  const png = await page.screenshot({ clip, scale: 'css', path });
  const observed = await page.evaluate(async ({ base64, dark }) => {
    const image = new Image();
    image.src = `data:image/png;base64,${base64}`;
    await image.decode();
    const canvas = document.createElement('canvas');
    canvas.width = image.width;
    canvas.height = image.height;
    const context = canvas.getContext('2d');
    context.drawImage(image, 0, 0);
    const { data, width, height } = context.getImageData(0, 0, canvas.width, canvas.height);
    const backgroundAt = (Math.floor(height / 2) * width + width - 3) * 4;
    const background = (data[backgroundAt] + data[backgroundAt + 1] + data[backgroundAt + 2]) / 3;
    const ink = (x, y) => {
      const i = (y * width + x) * 4;
      const channels = [data[i], data[i + 1], data[i + 2]];
      const brightness = (channels[0] + channels[1] + channels[2]) / 3;
      return (dark ? brightness - background : background - brightness) > 45 && Math.max(...channels) - Math.min(...channels) < 60;
    };
    const columns = [];
    for (let x = 0; x < width; x++) {
      let start = 0;
      let longest = { x, y: 0, height: 0 };
      for (let y = 0; y <= height; y++) {
        if (y < height && ink(x, y)) continue;
        if (y - start > longest.height) longest = { x, y: start, height: y - start };
        start = y + 1;
      }
      columns.push(longest);
    }
    const longest = Math.max(...columns.map(column => column.height));
    if (longest < 10) return { error: 'no painted caret-length stroke', longest };
    // Glyph stems can be similarly tall; the collapsed end caret is the
    // rightmost full-height foreground stroke, beyond the final glyph.
    const right = columns.findLast(column => column.height >= longest - 1);
    let left = right.x;
    while (left > 0 && columns[left - 1].height >= longest - 1 && Math.abs(columns[left - 1].y - right.y) <= 1) left--;
    return { x: left, y: right.y, width: right.x - left + 1, height: right.height };
  }, { base64: png.toString('base64'), dark });
  assert.equal(observed.error, undefined, JSON.stringify(observed));
  const painted = { ...observed, x: observed.x + clip.x, y: observed.y + clip.y };
  assert.ok(painted.width <= 3, `painted caret is not a narrow stroke: ${JSON.stringify(painted)}`);
  assert.ok(Math.abs(painted.x - requested.x) <= 2 && Math.abs(painted.y - requested.y) <= 2 && Math.abs(painted.height - requested.height) <= 2 && Math.abs(painted.width - requested.width) <= 2,
    `Requested IME geometry does not match the painted caret: ${JSON.stringify({ requested, painted })}`);
  return { requested, painted };
}
