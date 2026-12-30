import React from 'react'
import {Direction, Dialog} from 'radix-ui'
import {Button} from './generated/button'
import {Tooltip, TooltipProvider, TooltipTrigger, TooltipContent} from './generated/tooltip'
import cases from '../testdata/tooltip-interaction.json'

export function TooltipInteractionScene() {
  const query = new URLSearchParams(location.search)
  const fixture = cases.find(value => value.name === query.get('case')) ?? cases[0]
  const options = fixture.options as Record<string, any>
  const dir = fixture.direction === 'rtl' ? 'rtl' : 'ltr'
  const [clicks, setClicks] = React.useState(0)
  const trigger = (id: string, x: number, y: number) => <Tooltip disableHoverableContent={query.has('disable-hover')}>
    <TooltipTrigger asChild><Button data-id={id} style={{position:'absolute', left:x, top:y, width:fixture.anchor.W, height:fixture.anchor.H, minWidth:0, padding:0}}>Help</Button></TooltipTrigger>
    <TooltipContent data-id={`${id}-popup`} dir={dir} side={options.Side} align={options.Align} sideOffset={options.SideOffset} alignOffset={options.AlignOffset} collisionPadding={options.CollisionPadding} style={{width:100, height:28, animation:'none'}}>Help</TooltipContent>
  </Tooltip>
  const content = <>
    <Button data-id="covered" style={{position:'absolute', left:fixture.want.X, top:fixture.want.Y, width:100, height:28}} onClick={() => setClicks(value => value+1)}>Covered</Button>
    {trigger('first', fixture.anchor.X, fixture.anchor.Y)}
    {query.has('timing') && trigger('second', 230, 230)}
    <output data-id="clicks">{clicks}</output>
  </>
  return <Direction.Provider dir={dir}><TooltipProvider delayDuration={Number(query.get('delay') ?? 0)} skipDelayDuration={Number(query.get('skip') ?? 300)}>
    {query.has('dialog') ? <Dialog.Root defaultOpen><Dialog.Portal><Dialog.Content data-id="dialog" aria-describedby={undefined} style={{position:'fixed', inset:0}}><Dialog.Title>Tooltip focus test</Dialog.Title>{content}</Dialog.Content></Dialog.Portal></Dialog.Root> : content}
  </TooltipProvider></Direction.Provider>
}
