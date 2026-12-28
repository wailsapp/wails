// Plain-text wrapping fixture; defaultOpen isolates layout from interaction timers.
import React from 'react'
import {Button} from './generated/button'
import {Tooltip, TooltipProvider, TooltipTrigger, TooltipContent} from './generated/tooltip'
import cases from '../testdata/tooltip-text.json'

export function TooltipTextScene() {
  const query = new URLSearchParams(location.search)
  const fixture = cases.find(value => value.name === query.get('case'))
  if (!fixture) throw new Error('Unknown tooltip text fixture')
  document.documentElement.classList.toggle('dark', query.get('theme') === 'dark')
  return <TooltipProvider delayDuration={700} skipDelayDuration={300}>
    <Tooltip defaultOpen>
      <TooltipTrigger asChild><Button data-id="tooltip-anchor"
        style={{position:'absolute', left:20, top:200, width:100, height:32, padding:0}}>Help</Button></TooltipTrigger>
      <TooltipContent data-id="tooltip-popup" collisionPadding={8}
        style={{maxWidth:`min(${fixture.maxWidth}px, calc(100vw - 16px))`}}>
        <span data-id="tooltip-text">{fixture.text}</span>
      </TooltipContent>
    </Tooltip>
  </TooltipProvider>
}
