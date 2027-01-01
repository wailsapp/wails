import React from 'react'
import {Direction} from 'radix-ui'
import {Button} from './generated/button'
import {Popover,PopoverTrigger,PopoverContent} from './generated/popover'
import cases from '../testdata/popover-placement.json'

export function PopoverPlacementScene(){
 const name=new URLSearchParams(location.search).get('case')
 const fixture=cases.find(value=>value.name===name)??cases[0]
 const anchor=fixture.anchor
 const options=fixture.options as Record<string,any>
 return <Direction.Provider dir={fixture.direction==='rtl'?'rtl':'ltr'}>
  <Popover defaultOpen>
   <PopoverTrigger asChild><Button data-id="placement-anchor" style={{position:'absolute',left:anchor.X,top:anchor.Y,width:anchor.W,height:anchor.H,minWidth:0,padding:0}}>Open</Button></PopoverTrigger>
   <PopoverContent data-id="placement-popup" dir={fixture.direction==='rtl'?'rtl':'ltr'} side={options.Side} align={options.Align} sideOffset={options.SideOffset} alignOffset={options.AlignOffset} collisionPadding={options.CollisionPadding} avoidCollisions={!options.DisableCollisions} onOpenAutoFocus={event=>event.preventDefault()} style={{width:200,height:100}}>
    Native placement reference
   </PopoverContent>
  </Popover>
 </Direction.Provider>
}
