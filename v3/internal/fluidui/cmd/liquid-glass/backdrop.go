package main

// The studies use original procedural imagery, not redistributed Apple photos.
// Coordinates and optics remain stable while the optional backdrop moves.
const demoBackdropShader = `//kage:unit pixels
package main
var Stage vec4
var Mode int
var Phase float
func box(p,half vec2)float{q:=abs(p)-half;return length(max(q,vec2(0)))+min(max(q.x,q.y),0)}
func Fragment(position vec4,uv vec2,color vec4)vec4{
 p:=position.xy-imageDstOrigin()
 q:=(p-Stage.xy)/Stage.zw
 coverage:=clamp(0.5-(box(p-Stage.xy-Stage.zw/2,Stage.zw/2-vec2(20))-20),0,1)
 if coverage<=0{return vec4(0)}
 q.x+=sin(Phase*.34)*.12
 q.y+=cos(Phase*.26)*.08
 rgb:=vec3(0.28,0.73,0.90)
 if Mode==0{
  // Rose-coloured petals and leaf silhouettes provide high frequency lens cues.
  for i:=0;i<13;i++{
   a:=float(i)*2.399
   center:=vec2(.18+sin(a)*.22,.46+cos(a)*.50)
   delta:=q-center
   petal:=1-smoothstep(.115,.155,length(delta*vec2(.9,1)))
   rose:=mix(vec3(.67,.06,.30),vec3(1,.67,.76),float(i)/13)
   rgb=mix(rgb,rose,petal)
  }
  for i:=0;i<9;i++{
   fi:=float(i)
   cy:=.07+fi*.125
   branch:=1-smoothstep(.004,.011,abs(q.y-cy-(q.x-.62)*.34))
   branch*=smoothstep(.47,.55,q.x)
   rgb=mix(rgb,vec3(.36,.25,.12),branch)
   leaf:=1-smoothstep(.85,1,length((q-vec2(.70+sin(fi*5)*.18,cy+.03))*vec2(15,32)))
   rgb=mix(rgb,vec3(.57,.51,.15),leaf)
  }
 }else if Mode==1{
  rgb=vec3(.98,.97,.96)

 }else{
  p=q*vec2(17,9)
  row:=floor(p.y)
  p.x+=mod(row,2)*.5
  tile:=fract(p)
  mortar:=smoothstep(.04,.08,min(min(tile.x,1-tile.x),min(tile.y,1-tile.y)))
  brick:=mix(vec3(.71,.36,.21),vec3(.88,.58,.38),fract(sin(floor(p.x)*13+row*7)*1453))
  rgb=mix(vec3(.83,.80,.70),brick,mortar)
 }
 return vec4(rgb*coverage,coverage)
}`
