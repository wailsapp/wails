// Keep browser verification off the desktop GPU, including software GL fallback.
import {existsSync} from 'node:fs'
import path from 'node:path'
import {chromium} from 'playwright'

export const softwareRenderingMode='software CPU; GPU compositing, GL and software GL rasterizer disabled'

function browserExecutable(){
  if(process.env.CHROME)return process.env.CHROME
  const candidates=process.platform==='win32'
    ? [process.env.PROGRAMFILES,process.env['PROGRAMFILES(X86)'],process.env.LOCALAPPDATA]
      .filter(Boolean).flatMap(root=>[
        path.join(root,'Google','Chrome','Application','chrome.exe'),
        path.join(root,'Microsoft','Edge','Application','msedge.exe'),
      ])
    : process.platform==='darwin'
      ? ['/Applications/Google Chrome.app/Contents/MacOS/Google Chrome']
      : ['/usr/bin/google-chrome','/usr/bin/chromium','/usr/bin/chromium-browser']
  // Playwright's installed Chromium also works when no system browser is present.
  return candidates.find(existsSync)??chromium.executablePath()
}

export function softwareBrowserOptions(){
  return {
    headless:true,
    executablePath:browserExecutable(),
    args:['--no-sandbox','--force-color-profile=srgb','--disable-gpu','--disable-gpu-compositing','--disable-software-rasterizer','--use-gl=disabled'],
  }
}
