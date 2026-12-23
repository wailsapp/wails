import fs from 'node:fs/promises'
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { build } from 'esbuild'

const names = ['button', 'badge', 'checkbox', 'switch', 'input', 'slider', 'progress', 'separator', 'card', 'label', 'toggle', 'tabs', 'accordion', 'radio-group', 'textarea', 'select', 'scroll-area', 'avatar', 'breadcrumb', 'pagination', 'table', 'dropdown-menu', 'toggle-group', 'alert', 'dialog', 'popover', 'tooltip', 'kbd', 'spinner', 'empty', 'item', 'aspect-ratio', 'carousel', 'calendar', 'command', 'sheet', 'alert-dialog', 'collapsible', 'resizable', 'input-otp', 'input-group', 'hover-card', 'button-group', 'context-menu', 'combobox']
await fs.mkdir('generated', { recursive: true })
for (const name of names) {
  const item = JSON.parse(await fs.readFile(`upstream/${name}.json`, 'utf8'))
  const source = item.files[0].content.replaceAll('from "cn"', 'from "./cn"').replace(/@\/registry\/new-york-v4\/ui\//g, './')
  await fs.writeFile(`generated/${name}.tsx`, source)
}
await fs.writeFile('generated/cn.ts', 'import {clsx} from "clsx";import {twMerge} from "tailwind-merge";export function cn(...v:any[]){return twMerge(clsx(v))}')
const theme = JSON.parse(await fs.readFile('upstream/theme-neutral.json', 'utf8')).cssVars
const vars = values => Object.entries(values).map(([key,value])=>`--${key}:${value};`).join('\n')
const colors = ['background','foreground','card','card-foreground','popover','popover-foreground','primary','primary-foreground','secondary','secondary-foreground','muted','muted-foreground','accent','accent-foreground','destructive','border','input','ring']
await fs.writeFile('generated/input.css', `@import "tailwindcss";
@custom-variant dark (&:is(.dark *));
@source "./";
@source "../gallery.tsx";
@source "../advanced-scenes.tsx";
@source "../input-otp-scene.tsx";
@source "../input-group-scene.tsx";
@source "../hover-card-scene.tsx";
@source "../button-group-scene.tsx";
@source "../context-menu-scene.tsx";
@source "../combobox-scene.tsx";
@theme inline {
--font-sans:Inter;
${colors.map(c=>`--color-${c}:var(--${c});`).join('\n')}
--radius-sm:calc(var(--radius) - 4px);
--radius-md:calc(var(--radius) - 2px);
--radius-lg:var(--radius);
--radius-xl:calc(var(--radius) + 4px);
}
:root { ${vars(theme.light)} }
.dark { ${vars(theme.dark)} }
@font-face { font-family:Inter;src:url('/assets/Inter.ttf');font-weight:100 900; }
html {font-size:16px;}
body,#root {margin:0;width:772px;height:636px;background:var(--background);color:var(--foreground);font-family:Inter;font-size:14px;}
@layer base { * { @apply border-border outline-ring/50; } }
* {box-sizing:border-box;}
`)
// Run the CLI with Node directly: npm's .cmd shim is not an executable on Windows.
const tailwindPackage = new URL(import.meta.resolve('@tailwindcss/cli/package.json'))
const tailwind = JSON.parse(await fs.readFile(tailwindPackage, 'utf8'))
const tailwindCLI = fileURLToPath(new URL(tailwind.bin.tailwindcss, tailwindPackage))
execFileSync(process.execPath, [tailwindCLI,'-i','generated/input.css','-o','generated/style.css','--minify'], {stdio:'inherit'})
await build({entryPoints:['gallery.tsx'],bundle:true,outfile:'generated/gallery.js',jsx:'automatic',format:'esm',define:{'process.env.NODE_ENV':'"production"'}})
