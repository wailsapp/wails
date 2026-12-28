import assert from 'node:assert/strict'
import {test} from 'node:test'
import {swiftShaderBrowserOptions,verifySwiftShaderBrowser} from './swiftshader-browser.mjs'

test('launch explicitly selects the software GLES driver, not the WebGL-only fallback',()=>{
  const options=swiftShaderBrowserOptions()
  assert.ok(options.args.includes('--use-angle=swiftshader'))
  assert.ok(options.args.includes('--enable-gpu-rasterization'))
  assert.equal(options.env.LIBGL_ALWAYS_SOFTWARE,'1')
  assert.ok(!options.args.includes('--disable-gpu'))
})

test('verification fails closed on hardware, disabled rasterization/compositing, or missing evidence',async()=>{
  const valid={auxAttributes:{glRenderer:'ANGLE (Google, Vulkan 1.3 (SwiftShader Device (Subzero)))'},featureStatus:{rasterization:'enabled_force',gpu_compositing:'enabled'},devices:[]}
  const cases=[
    {gpu:valid,accept:true},
    {gpu:{...valid,auxAttributes:{glRenderer:'ANGLE (NVIDIA GPU)'}},accept:false},
    {gpu:{...valid,featureStatus:{...valid.featureStatus,rasterization:'disabled_software'}},accept:false},
    {gpu:{...valid,featureStatus:{...valid.featureStatus,gpu_compositing:'disabled_software'}},accept:false},
    {gpu:{},accept:false},
    {gpu:undefined,accept:false},
  ]
  for(const {gpu,accept} of cases){
    let detached=false
    const browser={newBrowserCDPSession:async()=>({send:async method=>{
      assert.equal(method,'SystemInfo.getInfo')
      return {gpu}
    },detach:async()=>{detached=true}})}
    if(accept)assert.equal((await verifySwiftShaderBrowser(browser)).verified,true)
    else await assert.rejects(verifySwiftShaderBrowser(browser),/Expected SwiftShader/)
    assert.ok(detached)
  }
})
