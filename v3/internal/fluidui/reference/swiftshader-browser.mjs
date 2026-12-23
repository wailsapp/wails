// Exercise Chromium's GPU raster/compositor paths on a verified software device.
// This is an explicit alternative to software-browser.mjs, not a fallback.
import {softwareBrowserOptions} from './software-browser.mjs'

export function swiftShaderBrowserOptions(){
  const {headless,executablePath}=softwareBrowserOptions()
  return {
    headless,executablePath,
    args:['--no-sandbox','--force-color-profile=srgb','--use-gl=angle','--use-angle=swiftshader','--enable-gpu-rasterization'],
    env:{...process.env,LIBGL_ALWAYS_SOFTWARE:'1'},
  }
}

// Call before creating a page or capturing pixels. Launch flags alone are not
// evidence that Chromium accepted the driver or enabled GPU rasterization.
export async function verifySwiftShaderBrowser(browser){
  const session=await browser.newBrowserCDPSession()
  try {
    const {gpu}=await session.send('SystemInfo.getInfo')
    const renderer=gpu?.auxAttributes?.glRenderer??''
    const rasterization=gpu?.featureStatus?.rasterization??''
    const compositing=gpu?.featureStatus?.gpu_compositing??''
    if(!renderer.includes('SwiftShader Device')||!rasterization.startsWith('enabled')||!compositing.startsWith('enabled')){
      throw Error(`Expected SwiftShader with GPU rasterization and compositing; got renderer=${renderer}, rasterization=${rasterization}, compositing=${compositing}`)
    }
    return {renderer,rasterization,compositing,devices:gpu.devices,verified:true,software:true}
  } finally {await session.detach()}
}
