import React from 'react'
import {InputGroup,InputGroupAddon,InputGroupInput,InputGroupTextarea,InputGroupText,InputGroupButton} from './generated/input-group'
import {Label} from './generated/label'
import {Card} from './generated/card'
const place=(x:number,y:number,w:number,h:number):React.CSSProperties=>({position:'absolute',left:x,top:y,width:w,height:h})
export function InputGroupScene(){return <>
 <div style={{...place(32,24,708,28),display:'flex',alignItems:'center',fontSize:22,fontWeight:600}}>shadcn/ui · Input groups</div>
 {([[32,62,'Search with addons'],[400,62,'Compact action'],[32,162,'Textarea and block addon'],[400,162,'Invalid'],[400,242,'Disabled'],[400,362,'Focused']] as const).map(([x,y,text])=><Label key={text} style={place(x,y,340,22)}>{text}</Label>)}
 <InputGroup data-id="inputgroup-search" style={place(32,92,340,36)}><InputGroupInput placeholder="Search components..."/><InputGroupAddon><InputGroupText>Find</InputGroupText></InputGroupAddon><InputGroupAddon align="inline-end"><InputGroupText>12 results</InputGroupText></InputGroupAddon></InputGroup>
 <InputGroup style={place(400,92,340,36)}><InputGroupInput defaultValue="Native UI"/><InputGroupAddon align="inline-end"><InputGroupButton variant="secondary">Copy</InputGroupButton></InputGroupAddon></InputGroup>
 <InputGroup style={place(32,192,340,152)}><InputGroupTextarea defaultValue={'Describe your project.\nAdd a few details...'}/><InputGroupAddon align="block-end"><InputGroupText className="flex-1">0 / 280</InputGroupText><InputGroupButton variant="default">Send</InputGroupButton></InputGroupAddon></InputGroup>
 <InputGroup style={place(400,192,340,36)}><InputGroupInput defaultValue="invalid value" aria-invalid="true"/><InputGroupAddon><InputGroupText>@</InputGroupText></InputGroupAddon></InputGroup>
 <InputGroup data-disabled="true" style={place(400,272,340,36)}><InputGroupInput disabled defaultValue="Unavailable"/><InputGroupAddon align="inline-end"><InputGroupText>px</InputGroupText></InputGroupAddon></InputGroup>
 <InputGroup style={place(400,392,340,36)}><InputGroupInput autoFocus defaultValue="Focus stays in Go"/><InputGroupAddon align="inline-end"><InputGroupText>px</InputGroupText></InputGroupAddon></InputGroup>
 <Card style={place(32,494,708,110)}/><Label style={place(56,514,660,22)}>Go events</Label><div className="text-muted-foreground" style={{...place(56,546,660,26),display:'flex',alignItems:'center'}}>Addons share the frame. Editing and buttons keep their behavior.</div>
 </>}
