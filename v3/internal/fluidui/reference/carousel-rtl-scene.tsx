// Isolated RTL composition from f3bfe9a10aae93979f6195271f2232b53d9e4415.
// The generated shadcn component is unchanged. Logical gutters, controls,
// inherited-direction resolution and optional keyboard behavior use public props.
import React from 'react'
import {Carousel,CarouselContent,CarouselItem,CarouselPrevious,CarouselNext,type CarouselApi} from './generated/carousel'
import {Button} from './generated/button'
import {Card} from './generated/card'
import cases from '../testdata/carousel-rtl-sizing.json'

export function CarouselRTLScene(){
  const query=new URLSearchParams(location.search)
  const fixture=cases.find(value=>value.name===query.get('case'))??cases[0]
  const [size,setSize]=React.useState({width:fixture.width,height:fixture.height,basis:fixture.basis})
  const [directions,setDirections]=React.useState({ancestor:query.get('ancestor')??'ltr',local:query.get('local')??fixture.direction})
  const [effective,setEffective]=React.useState<'ltr'|'rtl'>(fixture.direction==='rtl'?'rtl':'ltr')
  const [api,setApi]=React.useState<CarouselApi>()
  const vertical=fixture.vertical??false,rtl=effective==='rtl'
  React.useLayoutEffect(()=>{
    const root=document.querySelector('[data-id="sizing-carousel"]')!
    setEffective(getComputedStyle(root).direction==='rtl'?'rtl':'ltr')
  },[directions])
  React.useEffect(()=>{
    Object.assign(window,{carouselSizing:{api,resize:setSize,direction:setDirections}})
    return ()=>{delete (window as any).carouselSizing}
  },[api])
  const spacing=carouselRTLSpacing(vertical,rtl,fixture.gap??16,size.height)
  const logical=query.get('keyboard')==='logical'
  return <section dir={directions.ancestor}>
    <Carousel data-id="sizing-carousel" setApi={setApi} tabIndex={query.has('keyboard')?0:undefined}
      dir={directions.local==='inherit'?undefined:directions.local}
      opts={{align:(fixture.align??'center') as 'start'|'center'|'end',loop:fixture.loop??false,
        duration:query.has('motion')?25:0,direction:effective}}
      orientation={vertical?'vertical':'horizontal'}
      {...(logical?{onKeyDownCapture:(event:React.KeyboardEvent<HTMLDivElement>)=>logicalCarouselKey(event,api,vertical,rtl)}:{})}
      style={{position:'absolute',left:60,top:60,width:size.width,height:size.height}}>
      <CarouselContent style={spacing.track}>
        {size.basis.map((basis,index)=><CarouselItem key={index} style={{...spacing.item,flexBasis:basis||'100%'}}>
          <Card data-slide={index} style={{height:'100%',width:'100%',padding:0,alignItems:'center',justifyContent:'center'}}>
            <Button data-slide-button={index} variant="outline" onClick={event=>event.currentTarget.dataset.clicked='true'}
              style={{width:88,height:36}}>Slide {index+1}</Button>
          </Card>
        </CarouselItem>)}
      </CarouselContent>
      <CarouselPrevious data-focus="carousel::previous" style={!vertical&&rtl?{left:'auto',right:-48,rotate:'180deg'}:undefined}/>
      <CarouselNext data-focus="carousel::next" style={!vertical&&rtl?{right:'auto',left:-48,rotate:'180deg'}:undefined}/>
    </Carousel>
  </section>
}

function logicalCarouselKey(event:React.KeyboardEvent<HTMLDivElement>,api:CarouselApi,vertical:boolean,rtl:boolean){
  const previous=vertical?'ArrowUp':rtl?'ArrowRight':'ArrowLeft'
  const next=vertical?'ArrowDown':rtl?'ArrowLeft':'ArrowRight'
  if(event.key===previous){event.preventDefault();api?.scrollPrev()}
  else if(event.key===next){event.preventDefault();api?.scrollNext()}
}

function carouselRTLSpacing(vertical:boolean,rtl:boolean,gap:number,height:number){
  const track:React.CSSProperties={height}
  const item:React.CSSProperties={paddingLeft:0,paddingRight:0,paddingTop:0}
  if(vertical){track.height=height+gap;track.marginTop=-gap;item.paddingTop=gap}
  else{track.marginLeft=rtl?0:-gap;track.marginRight=rtl?-gap:0;item[rtl?'paddingRight':'paddingLeft']=gap}
  return {track,item}
}
