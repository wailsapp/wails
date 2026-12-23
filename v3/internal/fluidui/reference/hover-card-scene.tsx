import React from 'react'
import {Button} from './generated/button'
import {Card} from './generated/card'
import {Label} from './generated/label'
import {HoverCard,HoverCardTrigger,HoverCardContent} from './generated/hover-card'

const place=(x:number,y:number,w:number,h:number):React.CSSProperties=>({position:'absolute',left:x,top:y,width:w,height:h})
const title=(text:string)=><div style={{...place(32,24,708,28),display:'flex',alignItems:'center',fontSize:22,fontWeight:600}}>{text}</div>
const label=(x:number,y:number,w:number,text:string)=><Label style={place(x,y,w,22)}>{text}</Label>

export function HoverCardScene(){return <>
 {title('shadcn/ui · Hover previews')}
 {label(48,62,300,'Delayed pointer and focus preview')}
 {label(448,62,292,'Positioned above the trigger')}
 <HoverCard defaultOpen><HoverCardTrigger asChild><Button data-id="hover-trigger" variant="link" style={place(112,92,128,36)}>@shadcn</Button></HoverCardTrigger><HoverCardContent data-id="hover-preview"><div className="space-y-1"><h4 className="text-sm font-semibold">@shadcn</h4><p className="text-sm">Go widgets with browser-style layout, scrolling, and keyboard input.</p></div></HoverCardContent></HoverCard>
 <HoverCard defaultOpen><HoverCardTrigger asChild><Button data-id="hover-above-trigger" variant="link" style={place(512,392,192,36)}>Rendering details</Button></HoverCardTrigger><HoverCardContent data-id="hover-above" side="top"><div className="space-y-1"><h4 className="text-sm font-semibold">Rendering details</h4><p className="text-sm">Themed components share one layout and event model.</p></div></HoverCardContent></HoverCard>
 <Card style={place(32,494,708,110)}/>
 {label(56,514,660,'Go events')}
 <div className="text-muted-foreground" style={{...place(56,546,660,26),display:'flex',alignItems:'center'}}>Hover or focus a trigger. Drag across preview text to select it.</div>
 </>}
