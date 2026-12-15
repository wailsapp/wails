# Video.js reference attribution

The floating native player skin adapts the default Video.js 10 layout and
interaction conventions in Go using FluidUI's existing native widgets and Lucide
icons. No Video.js JavaScript runtime, CSS or media provider is bundled.

Reference: [videojs/video.js](https://github.com/videojs/video.js/tree/48f79b8e69d9173174dcbdbf060c7d4a3e15562b)
(revision `48f79b8e69d9173174dcbdbf060c7d4a3e15562b`, inspected 2026-10-09).

Reviewed source:

- `packages/skins/src/skins/default/video/skin.tsx`
- `packages/skins/src/skins/default/video/layout/controls.tsx`
- `packages/skins/src/skins/shared/video/behaviors/hotkeys.tsx`
- `packages/skins/src/skins/shared/behaviors/playback-hotkeys.tsx`
- `packages/skins/src/styles/layout/controls.styles.ts`
- `packages/skins/src/styles/video/theme.css`

Copyright 2025-present Video.js contributors. Upstream's [license and trademark
notice](LICENSE) are retained here with the full [Apache License 2.0](Apache-2.0.txt).
FluidUI's adaptations live in `video_skin*.go`, with a different native widget
hierarchy, responsive layout and host capability interface. Feature mapping and
limitations are in [the port notes](../../docs/video-player-port.md).
