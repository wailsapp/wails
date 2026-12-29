import importlib.util
import json
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('generate_themes', Path(__file__).with_name('generate-themes.py'))
generator = importlib.util.module_from_spec(spec)
spec.loader.exec_module(generator)


class ThemeGenerationTests(unittest.TestCase):
    def test_known_colors_and_alpha(self):
        for css, expected in {
            'oklch(0 0 0)': 'RGB(0x000000)',
            'oklch(1 0 0)': 'RGB(0xffffff)',
            'oklch(0.145 0 0)': 'RGB(0x0a0a0a)',
            'oklch(0.577 0.245 27.325)': 'RGB(0xe7000b)',
            'oklch(1 0 0 / 10%)': 'color.NRGBA{255, 255, 255, 26}',
        }.items():
            self.assertEqual(generator.color(css), expected)
        with self.assertRaises(ValueError):
            generator.color('var(--unsupported)')

    def test_checked_in_tokens_reproduce_generated_go(self):
        snapshot = json.loads((generator.ROOT/'reference/upstream/theme-presets.json').read_text())
        tweakcn = json.loads((generator.ROOT/'reference/upstream/tweakcn-presets.json').read_text())
        self.assertEqual(generator.generate(snapshot, tweakcn), (generator.ROOT.parent.parent/'pkg/fluidui/theme_presets.go').read_bytes())

    def test_radius_units_and_invalid_values(self):
        for css, expected in {'0': 0, '0px': 0, '1.4rem': 22.4, '.35rem': 5.6, '12px': 12}.items():
            self.assertAlmostEqual(generator.radius_pixels(css), expected)
        for css in ['1em', '12', '-1px', 'NaN', 'Infinity', '1e999rem', 'calc(1rem)', '16385px']:
            with self.assertRaises(ValueError):
                generator.radius_pixels(css)

    def test_native_fields_require_complete_palette_and_preserve_destructive_foreground(self):
        source = json.loads((generator.ROOT/'reference/upstream/tweakcn-presets.json').read_text())
        preset = next(entry for entry in source['themes'] if entry['name'] == 'catppuccin')
        values = preset['cssVars']['dark'].copy()
        output = '\n'.join(generator.theme_lines(values, 'dark'))
        self.assertIn('DestructiveForeground: RGB(0x1e1e2e)', output)
        self.assertIn('Radius: 5.6, Dark: true', output)
        self.assertNotIn('font-', output)
        del values['sidebar-ring']
        with self.assertRaises(KeyError):
            generator.theme_lines(values, 'dark')

    def test_focus_rings_reach_three_to_one(self):
        ring = generator.focus_ring('oklch(0.708 0 0)', ['oklch(1 0 0)', 'oklch(0.97 0 0)'])
        self.assertGreaterEqual(generator.contrast(ring, 'oklch(1 0 0)'), 3)
        self.assertGreaterEqual(generator.contrast(ring, 'oklch(0.97 0 0)'), 3)
        self.assertEqual(generator.focus_ring('oklch(0.5 0 0)', ['oklch(1 0 0)']), 'oklch(0.5 0 0)')

    def test_duplicate_presets_are_rejected(self):
        snapshot = json.loads((generator.ROOT/'reference/upstream/theme-presets.json').read_text())
        with self.assertRaises(ValueError):
            generator.generate(snapshot, {'source': 'test', 'themes': [snapshot['themes'][0]]})


if __name__ == '__main__':
    unittest.main()
