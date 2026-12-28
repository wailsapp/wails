import React from 'react'
import {Calendar} from './generated/calendar'
import cases from '../testdata/calendar-formatting.json'

export function CalendarFormattingScene(){
  const params=new URLSearchParams(location.search)
  const fixture=cases.find(c=>c.name===params.get('case'))??cases[0]
  const [month,setMonth]=React.useState(new Date(fixture.month+'T12:00:00'))
  const [selected,setSelected]=React.useState<Date|undefined>(new Date(fixture.month.slice(0,8)+'15T12:00:00'))
  const number=(value:number)=>String(value).replace(/[0-9]/g,d=>fixture.digits?.[Number(d)]??d)
  return <Calendar data-id="formatted-calendar" mode="single" month={month} onMonthChange={setMonth}
    selected={selected} onSelect={setSelected} today={new Date('2026-10-04T12:00:00')}
    dir={fixture.direction as 'ltr'|'rtl'} weekStartsOn={fixture.weekStartsOn as 0|1|6}
    formatters={{
      ...(fixture.months?{formatCaption:(date:Date)=>fixture.months[date.getMonth()]+' '+number(date.getFullYear())}:{}),
      ...(fixture.weekdays?{formatWeekdayName:(date:Date)=>fixture.weekdays[date.getDay()]}:{}),
      ...(fixture.digits?{formatDay:(date:Date)=>number(date.getDate())}:{}),
    }} style={{position:'absolute',left:20,top:30}}/>
}
