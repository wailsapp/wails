import React from 'react'
import {Button} from './generated/button'
import {Input} from './generated/input'
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription,DialogFooter,DialogClose} from './generated/dialog'
import cases from '../testdata/dialog-placement.json'

export function DialogPlacementScene(){
 const name=new URLSearchParams(location.search).get('case')
 const fixture=cases.find(value=>value.name===name)??cases[0]
 return <Dialog defaultOpen>
  <DialogContent data-id="dialog-panel" style={{width:fixture.size?.W,height:fixture.size?.H,gridTemplateRows:'auto minmax(0,1fr) auto'}}>
   <DialogHeader><DialogTitle>Edit profile</DialogTitle><DialogDescription>Update your details.</DialogDescription></DialogHeader>
   <div data-id="dialog-body" style={{display:'flex',flexDirection:'column',gap:12,minHeight:0}}>
    <Input aria-label="Name" style={{height:36}}/>
    <Input aria-label="Email" style={{height:36}}/>
   </div>
   <DialogFooter data-id="dialog-footer">
    <DialogClose asChild><Button variant="outline" style={{width:80,height:36}}>Cancel</Button></DialogClose>
    <DialogClose asChild><Button style={{width:96,height:36}}>Save</Button></DialogClose>
   </DialogFooter>
  </DialogContent>
 </Dialog>
}
