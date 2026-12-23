import React from 'react'
import {Calendar} from './generated/calendar'
import cases from '../testdata/calendar-direction.json'

const date = (value: string) => new Date(value+'T12:00:00')

export function CalendarDirectionScene() {
  const params = new URLSearchParams(location.search)
  const fixture = cases.find(value => value.name === params.get('case')) ?? cases[0]
  const [month, setMonth] = React.useState(date(fixture.month))
  const [selected, setSelected] = React.useState<Date | undefined>(date(fixture.selected))
  const [range, setRange] = React.useState<{from:Date,to?:Date} | undefined>({from:date('2026-10-08'),to:date('2026-10-20')})
  const props = {'data-id':'direction-calendar',dir:fixture.direction as 'ltr' | 'rtl',month,onMonthChange:setMonth,today:date('2026-10-04'),weekStartsOn:fixture.weekStartsOn as 0 | 1,disabled:fixture.disabled.map(date),style:{position:'absolute' as const,left:20,top:30}}
  return <div dir={params.get('parent')==='rtl'?'rtl':'ltr'}>{params.get('mode')==='range'
    ? <Calendar {...props} mode="range" selected={range} onSelect={setRange}/>
    : <Calendar {...props} mode="single" selected={selected} onSelect={setSelected}/>}</div>
}
