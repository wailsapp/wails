import React from 'react'
import { Button } from './generated/button'
import { ButtonGroup, ButtonGroupText, ButtonGroupSeparator } from './generated/button-group'
import { Label } from './generated/label'
import { Card } from './generated/card'

const place = (x: number, y: number, w?: number, h?: number): React.CSSProperties => ({ position: 'absolute', left: x, top: y, width: w, height: h })
const label = (x: number, y: number, text: string) => <Label style={place(x, y, 340, 22)}>{text}</Label>

export function ButtonGroupScene() {
  return <>
    <div style={{ ...place(32, 24, 708, 28), display: 'flex', alignItems: 'center', fontSize: 22, fontWeight: 600 }}>shadcn/ui · Button groups</div>
    {label(32, 62, 'Horizontal')}
    <ButtonGroup data-id="buttongroup-horizontal" style={place(32, 92)}>
      <Button variant="outline">Archive</Button><Button variant="outline">Report</Button><Button variant="outline">Delete</Button>
    </ButtonGroup>
    {label(400, 62, 'Vertical')}
    <ButtonGroup data-id="buttongroup-vertical" orientation="vertical" style={place(400, 92, 140)}>
      <Button variant="outline">Profile</Button><Button variant="outline">Billing</Button><Button variant="outline">Settings</Button>
    </ButtonGroup>
    {label(32, 156, 'Text and separators')}
    <ButtonGroup data-id="buttongroup-price" style={place(32, 186)}>
      <ButtonGroupText>$</ButtonGroupText><Button variant="outline">Amount</Button><ButtonGroupText>USD</ButtonGroupText>
    </ButtonGroup>
    <ButtonGroup data-id="buttongroup-save" style={place(32, 244)}>
      <Button>Save</Button><ButtonGroupSeparator/><Button>More</Button>
    </ButtonGroup>
    {label(32, 308, 'Nested groups')}
    <ButtonGroup data-id="buttongroup-nested" style={place(32, 338)}>
      <ButtonGroup><Button variant="outline">Previous</Button><Button variant="outline">Next</Button></ButtonGroup>
      <ButtonGroup><Button variant="outline">Undo</Button><Button variant="outline">Redo</Button></ButtonGroup>
    </ButtonGroup>
    {label(400, 256, 'States')}
    <ButtonGroup data-id="buttongroup-states" style={place(400, 286)}>
      <Button variant="outline">Enabled</Button><Button variant="outline" disabled>Disabled</Button><Button variant="outline" aria-invalid="true">Invalid</Button>
    </ButtonGroup>
    <Card style={place(32, 494, 708, 110)}/>
    <Label style={place(56, 514, 660, 22)}>Go events</Label>
    <div className="text-muted-foreground" style={{ ...place(56, 546, 660, 26), display: 'flex', alignItems: 'center' }}>Tab visits each button. Enter and Space activate it.</div>
  </>
}
