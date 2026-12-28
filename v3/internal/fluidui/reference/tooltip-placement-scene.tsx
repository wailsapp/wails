import React from 'react'
import {Direction} from 'radix-ui'
import {Button} from './generated/button'
import {Tooltip,TooltipProvider,TooltipTrigger,TooltipContent} from './generated/tooltip'
import cases from '../testdata/tooltip-placement.json'

export function TooltipPlacementScene(){
 const query=new URLSearchParams(location.search)
 const name=query.get('case')
 const fixture=cases.find(value=>value.name===name)??cases[0]
 const anchor=fixture.anchor
 const options=fixture.options as Record<string,any>
 const dir=fixture.direction==='rtl'?'rtl':'ltr'
 const tooltip=<Tooltip defaultOpen>
   <TooltipTrigger asChild><Button data-id="tooltip-anchor" style={{position:'absolute',left:anchor.X,top:anchor.Y,width:anchor.W,height:anchor.H,minWidth:0,padding:0}}>Help</Button></TooltipTrigger>
   <TooltipContent data-id="tooltip-popup" dir={dir} side={options.Side} align={options.Align} sideOffset={options.SideOffset} alignOffset={options.AlignOffset} collisionPadding={options.CollisionPadding} avoidCollisions={!options.DisableCollisions} style={{width:100,height:28}}>Help</TooltipContent>
  </Tooltip>
 return <Direction.Provider dir={dir}><TooltipProvider delayDuration={0}>
  {query.has('scroll')?<>
   <div data-id="tooltip-scroll" style={{position:'absolute',left:0,top:0,width:320,height:180,overflow:'auto'}}><div style={{position:'relative',height:600}}>{tooltip}</div></div>
   <div data-id="unrelated-scroll" style={{position:'absolute',left:0,top:200,width:100,height:50,overflow:'auto'}}><div style={{height:200}}>Other content</div></div>
  </>:tooltip}
 </TooltipProvider></Direction.Provider>
}
