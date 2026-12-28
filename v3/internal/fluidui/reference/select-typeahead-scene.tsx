import React from 'react'
import {Select,SelectContent,SelectItem,SelectTrigger,SelectValue} from './generated/select'

const options=[
 {value:'black',label:'Black'},
 {value:'blue',label:'Blue'},
 {value:'blue-gray',label:'Blue gray'},
 {value:'brown',label:'Brown',disabled:true},
 {value:'green',label:'Green'},
 {value:'new-york',label:'New York'},
 {value:'new-zealand',label:'New Zealand'},
 {value:'japanese',label:'日本語'},
]

export function SelectTypeaheadScene(){
 const [value,setValue]=React.useState('black')
 return <Select value={value} onValueChange={setValue}>
  <SelectTrigger data-id="typeahead-trigger" data-value={value} style={{position:'absolute',left:20,top:20,width:200}}><SelectValue/></SelectTrigger>
  <SelectContent position="popper">
   {options.map(option=><SelectItem key={option.value} value={option.value} disabled={option.disabled}>{option.label}</SelectItem>)}
  </SelectContent>
 </Select>
}
