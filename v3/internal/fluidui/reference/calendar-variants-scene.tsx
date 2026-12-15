import React from 'react'
import {Calendar} from './generated/calendar'
import fixtures from '../testdata/calendar-variants.json'

export function CalendarVariantsScene() {
  const params=new URLSearchParams(location.search)
  const f=fixtures.find(f=>f.name===params.get('case'))??fixtures[0]
  const [month,setMonth]=React.useState(new Date(f.month+'T12:00:00'))
  return <Calendar data-id="calendar-variants" mode="single" month={month} onMonthChange={setMonth}
    today={new Date('2026-10-04T12:00:00')} selected={new Date('2026-10-15T12:00:00')}
    showWeekNumber={f.weeks} hideNavigation={f.hideNavigation} fixedWeeks={f.fixedWeeks}
    ISOWeek={f.iso} weekStartsOn={f.weekStart as 0|1|6} firstWeekContainsDate={f.firstWeek as 1|4}
    dir={f.direction as 'ltr'|'rtl'}
    style={{position:'absolute',left:20,top:30,width:f.width||undefined,'--cell-size':`${f.size}px`} as React.CSSProperties}/>
}
