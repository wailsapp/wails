import React from 'react'
import {Calendar} from './generated/calendar'
import {Button} from './generated/button'
import cases from '../testdata/calendar-navigation.json'

const date=(value:string)=>new Date(value+'T12:00:00')

export function CalendarNavigationScene(){
  const fixture=cases.find(c=>c.name===new URLSearchParams(location.search).get('case'))??cases[0]
  const [selected,setSelected]=React.useState<Date|undefined>(fixture.selected?date(fixture.selected):undefined)
  return <>
    <Button data-id="before" style={{position:'absolute',left:20,top:5,width:100,height:24}}>Before</Button>
    <Calendar data-id="navigation-calendar" mode="single" defaultMonth={date(fixture.month)}
      selected={selected} onSelect={setSelected} today={date('2026-10-04')} dir={fixture.direction as 'ltr'|'rtl'}
      startMonth={fixture.min?date(fixture.min):undefined} endMonth={fixture.max?date(fixture.max):undefined}
      disabled={fixture.allDisabled?true:undefined} style={{position:'absolute',left:20,top:40}}/>
    <Button data-id="after" style={{position:'absolute',left:20,top:380,width:100,height:24}}>After</Button>
  </>
}
