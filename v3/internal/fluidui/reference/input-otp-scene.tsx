import React from 'react'
import {Card} from './generated/card'
import {Label} from './generated/label'
import {InputOTP, InputOTPGroup, InputOTPSeparator, InputOTPSlot} from './generated/input-otp'
import {REGEXP_ONLY_DIGITS, REGEXP_ONLY_DIGITS_AND_CHARS} from 'input-otp'

const place = (x: number, y: number, w: number, h: number): React.CSSProperties => ({position: 'absolute', left: x, top: y, width: w, height: h})

function Fixture({id, value, x, y, grouped = false, disabled = false, invalid = false, alphanumeric = false, active = false, transform = false}: {
  id: string; value: string; x: number; y: number; grouped?: boolean; disabled?: boolean; invalid?: boolean; alphanumeric?: boolean; active?: boolean; transform?: boolean;
}) {
  const slot = (index: number) => <InputOTPSlot key={index} index={index} aria-invalid={invalid || undefined}/>
  return <div style={place(x, y, grouped ? 256 : 216, 36)}><InputOTP data-id={id} maxLength={6} defaultValue={value} disabled={disabled} autoFocus={active}
    pattern={alphanumeric ? REGEXP_ONLY_DIGITS_AND_CHARS : REGEXP_ONLY_DIGITS}
    pasteTransformer={transform ? value => value.replaceAll('-', '') : undefined}>
    {grouped ? <><InputOTPGroup>{[0, 1, 2].map(slot)}</InputOTPGroup><InputOTPSeparator/><InputOTPGroup>{[3, 4, 5].map(slot)}</InputOTPGroup></> : <InputOTPGroup>{[0, 1, 2, 3, 4, 5].map(slot)}</InputOTPGroup>}
  </InputOTP></div>
}

export function InputOTPScene() {
  const labels: [number, number, string][] = [
    [32, 62, 'One-time code'], [420, 62, 'Grouped slots'],
    [32, 162, 'Complete code'], [420, 162, 'Alphanumeric'],
    [32, 262, 'Disabled'], [420, 262, 'Paste a dashed code'],
    [32, 362, 'Invalid'], [420, 362, 'Active slot'],
  ]
  return <>
    <div style={{...place(32, 24, 708, 28), display: 'flex', alignItems: 'center', fontSize: 22, fontWeight: 600}}>shadcn/ui · Input OTP</div>
    {labels.map(([x, y, text]) => <Label key={text} style={place(x, y, 320, 22)}>{text}</Label>)}
    <Fixture id="otp-empty" value="" x={32} y={92}/>
    <Fixture id="otp-grouped" value="12" x={420} y={92} grouped/>
    <Fixture id="otp-filled" value="123456" x={32} y={192}/>
    <Fixture id="otp-alpha" value="A7K3M9" x={420} y={192} grouped alphanumeric/>
    <Fixture id="otp-disabled" value="123" x={32} y={292} disabled/>
    <Fixture id="otp-paste" value="23" x={420} y={292} grouped transform/>
    <Fixture id="otp-invalid" value="12" x={32} y={392} invalid/>
    <Fixture id="otp-active" value="12" x={420} y={392} grouped active/>
    <Card style={place(32, 494, 708, 110)}/>
    <Label style={place(56, 514, 660, 22)}>Go events</Label>
    <div className="text-muted-foreground" style={{...place(56, 546, 660, 26), display: 'flex', alignItems: 'center'}}>Type a code, paste, or use arrow keys to select a slot.</div>
  </>
}
