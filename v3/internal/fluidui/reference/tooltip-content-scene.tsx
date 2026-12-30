import React from 'react'
import {Direction} from 'radix-ui'
import {Button} from './generated/button'
import {Kbd} from './generated/kbd'
import {Tooltip,TooltipProvider,TooltipTrigger,TooltipContent} from './generated/tooltip'
import cases from '../testdata/tooltip-content.json'

export function TooltipContentScene(){
 const query=new URLSearchParams(location.search)
 const fixture=cases.find(value=>value.name===query.get('case'))??cases[0]
 const dir=fixture.direction==='rtl'?'rtl':'ltr'
 return <Direction.Provider dir={dir}><TooltipProvider delayDuration={0}>
  <Tooltip defaultOpen>
   <TooltipTrigger asChild><Button data-id="tooltip-anchor" style={{position:'absolute',left:20,top:200,width:100,height:32,padding:0}}>Help</Button></TooltipTrigger>
   <TooltipContent data-id="tooltip-popup" dir={dir} collisionPadding={8} style={{maxWidth:fixture.maxWidth?`min(${fixture.maxWidth}px, calc(100vw - 16px))`:undefined,animation:'none'}}>
    {fixture.rich?<div style={{display:'flex',flexDirection:'column',gap:4}}>
     <div data-id="title" style={{fontSize:12,lineHeight:'16px',fontWeight:600}}>Save changes</div>
     <p data-id="body" style={{fontSize:14,lineHeight:'20px',fontWeight:500,textWrap:'wrap',flexGrow:fixture.grow?1:undefined}}>{fixture.body??'Keep your work safe while you move between projects.'}</p>
     <div data-id="shortcut" style={{display:'flex',gap:8,alignItems:'center'}}>
      <span data-id="label">Shortcut</span><Kbd data-id="key">Ctrl+S</Kbd>
     </div>
    </div>:<span data-id="tooltip-text">{fixture.text}</span>}
   </TooltipContent>
  </Tooltip>
 </TooltipProvider></Direction.Provider>
}
