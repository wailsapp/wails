package opengl

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphics"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl/gl"
)

// RestoreBrowserContext recreates native objects while retaining the stable
// image and shader IDs referenced by the command queue and atlas. No GPU readback
// is added to normal frames. Uploaded pixels are restored separately by atlas.
func (g *Graphics) RestoreBrowserContext() error {
	ctx, err := gl.NewDefaultContext(g.glContext)
	if err != nil {
		return err
	}
	g.context = context{ctx: ctx}
	g.state = openGLState{}
	g.activatedTextures = nil
	g.drawCalled = false
	if err := g.Initialize(); err != nil {
		return err
	}
	for _, i := range g.images {
		i.framebuffer = nil
		i.texture = 0
		if !i.screen {
			texture, err := g.context.newTexture(graphics.InternalImageSize(i.width), graphics.InternalImageSize(i.height))
			if err != nil {
				return err
			}
			i.texture = texture
		}
	}
	for _, s := range g.shaders {
		if err := s.compile(); err != nil {
			return err
		}
	}
	return nil
}
