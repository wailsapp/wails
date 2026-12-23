// Sizing/focus port from f3bfe9a10aae93979f6195271f2232b53d9e4415.
// The 14 non-RTL fixtures retain the branch's public shadcn/Embla composition.
import React from 'react'
import {Carousel,CarouselContent,CarouselItem,CarouselPrevious,CarouselNext,type CarouselApi} from './generated/carousel'
import {Button} from './generated/button'
import {Card} from './generated/card'
import cases from '../testdata/carousel-sizing.json'

export function CarouselSizingScene(){
  const query=new URLSearchParams(location.search)
  const focus=query.has('focus')
  const fixture=cases.find(c=>c.name===query.get('case'))??cases[0]
  const [size,setSize]=React.useState({width:fixture.width,height:fixture.height,basis:fixture.basis})
  const [api,setApi]=React.useState<CarouselApi>()
  React.useEffect(()=>{
    Object.assign(window,{carouselSizing:{api,resize:setSize}})
    return ()=>{delete (window as any).carouselSizing}
  },[api])
  const vertical=fixture.vertical??false
  const gap=fixture.gap??16
  const track:React.CSSProperties={height:size.height}
  const item:React.CSSProperties={paddingLeft:0,paddingRight:0,paddingTop:0}
  if(vertical){
    track.height=size.height+gap
    track.marginTop=-gap
    item.paddingTop=gap
  }else{
    track.marginLeft=-gap
    item.paddingLeft=gap
  }
  return <>
    {focus&&<Button data-focus="before" style={{position:'absolute',left:12,top:400,width:88,height:36}}>Before</Button>}
    <Carousel data-id="sizing-carousel" setApi={setApi} dir="ltr"
    opts={{align:(fixture.align??'center') as 'start'|'center'|'end',loop:fixture.loop??false,duration:query.has('motion')?25:0,direction:'ltr',watchFocus:focus&&vertical?resetVerticalFocusScroll:true}}
    orientation={vertical?'vertical':'horizontal'}
    style={{position:'absolute',left:60,top:60,width:size.width,height:size.height}}>
    <CarouselContent style={track}>
      {size.basis.map((basis,i)=><CarouselItem key={i} style={{...item,flexBasis:basis||'100%'}}>
        <Card data-slide={i} style={{height:'100%',width:'100%',padding:0,alignItems:'center',justifyContent:'center'}}>
          <Button data-slide-button={i} variant="outline" onClick={e=>e.currentTarget.dataset.clicked='true'}
            style={{width:88,height:36}}>Slide {i+1}</Button>
        </Card>
      </CarouselItem>)}
    </CarouselContent>
    <CarouselPrevious data-focus="carousel::previous"/>
    <CarouselNext data-focus="carousel::next"/>
  </Carousel>
    {focus&&<Button data-focus="after" style={{position:'absolute',left:112,top:400,width:88,height:36}}>After</Button>}
  </>
}

// Opt-in focus fixture correction, preserved from the branch: Embla 8.6.0's
// SlideFocus clears scrollLeft only. Reset browser-induced vertical overflow
// scroll before Embla selects a snap. Ordinary sizing mode is unchanged.
function resetVerticalFocusScroll(api:NonNullable<CarouselApi>){
  api.rootNode().scrollTop=0
  return true
}
