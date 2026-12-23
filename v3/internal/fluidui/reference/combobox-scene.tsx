import React from 'react'
import {Combobox,ComboboxInput,ComboboxContent,ComboboxList,ComboboxItem,ComboboxEmpty} from './generated/combobox'
import {Label} from './generated/label'
import {Card} from './generated/card'

const place=(x:number,y:number,w:number,h:number):React.CSSProperties=>({position:'absolute',left:x,top:y,width:w,height:h})
const frameworks=[
  {value:'next',label:'Next.js'},
  {value:'svelte',label:'Svelte'},
  {value:'vue',label:'Vue.js'},
  {value:'nuxt',label:'Nuxt.js',disabled:true},
  {value:'remix',label:'Remix'},
]

function FrameworkCombobox({x,y,open=false,value,disabled=false,clear=false}:{x:number,y:number,open?:boolean,value?:string,disabled?:boolean,clear?:boolean}){
  return <div style={place(x,y,280,36)}>
    <Combobox items={frameworks} defaultOpen={open} defaultValue={frameworks.find(item=>item.value===value)??null} autoHighlight={false} disabled={disabled}>
      <ComboboxInput data-id={open?'combobox-input':`combobox-${value}`} className="w-full" placeholder="Select a framework" disabled={disabled} showClear={clear}/>
      <ComboboxContent data-id={open?'combobox-popup':undefined}>
        <ComboboxEmpty>No frameworks found.</ComboboxEmpty>
        <ComboboxList>{item=><ComboboxItem key={item.value} value={item} disabled={item.disabled}>{item.label}</ComboboxItem>}</ComboboxList>
      </ComboboxContent>
    </Combobox>
  </div>
}

export function ComboboxScene(){return <>
  <div style={{...place(32,24,708,28),display:'flex',alignItems:'center',fontSize:22,fontWeight:600}}>shadcn/ui · Combobox</div>
  <Label style={place(32,62,280,22)}>Framework</Label>
  <Label style={place(400,62,280,22)}>Selected and clearable</Label>
  <Label style={place(400,194,280,22)}>Disabled</Label>
  <FrameworkCombobox x={32} y={92} open/>
  <FrameworkCombobox x={400} y={92} value="svelte" clear/>
  <FrameworkCombobox x={400} y={224} value="vue" disabled/>
  <Card style={place(32,494,708,110)}/>
  <Label style={place(56,514,660,22)}>Go events</Label>
  <div className="text-muted-foreground" style={{...place(56,546,660,26),display:'flex',alignItems:'center'}}>Type to filter, use arrow keys, and press Enter to select.</div>
</>}
