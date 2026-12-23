import React from 'react'
import {Button} from './generated/button'
import {Input} from './generated/input'
import {Textarea} from './generated/textarea'
import {Label} from './generated/label'
import {Card} from './generated/card'
import {Command,CommandInput,CommandList,CommandEmpty,CommandGroup,CommandItem,CommandSeparator,CommandShortcut} from './generated/command'
import {Sheet,SheetContent,SheetHeader,SheetTitle,SheetDescription,SheetFooter,SheetClose} from './generated/sheet'
import {AlertDialog,AlertDialogContent,AlertDialogHeader,AlertDialogTitle,AlertDialogDescription,AlertDialogFooter,AlertDialogCancel,AlertDialogAction} from './generated/alert-dialog'
import {Collapsible,CollapsibleTrigger,CollapsibleContent} from './generated/collapsible'
import {ResizablePanelGroup,ResizablePanel,ResizableHandle} from './generated/resizable'
const place=(x:number,y:number,w:number,h:number):React.CSSProperties=>({position:'absolute',left:x,top:y,width:w,height:h})
const title=(text:string)=><div style={{...place(32,24,708,28),display:'flex',alignItems:'center',fontSize:22,fontWeight:600}}>{text}</div>
const label=(x:number,y:number,w:number,text:string)=><Label style={place(x,y,w,22)}>{text}</Label>
const footer=(text:string)=><><Card style={place(32,494,708,110)}/>{label(56,514,660,'Go events')}<div className="text-muted-foreground" style={{...place(56,546,660,26),display:'flex',alignItems:'center'}}>{text}</div></>
function CommandFixture({id,query='',x,y,w,h}:{id:string,query?:string,x:number,y:number,w:number,h:number}) {return <Command data-id={id} style={place(x,y,w,h)}>
 <CommandInput placeholder="Type a command or search..." value={query}/>
 <CommandList><CommandEmpty>No results found.</CommandEmpty>
 <CommandGroup heading="Suggestions"><CommandItem value="calendar">Calendar</CommandItem><CommandItem value="search files">Search files</CommandItem><CommandItem value="calculator" disabled>Calculator</CommandItem></CommandGroup>
 <CommandSeparator/><CommandGroup heading="Settings"><CommandItem value="profile">Profile<CommandShortcut>Ctrl+P</CommandShortcut></CommandItem><CommandItem value="billing">Billing<CommandShortcut>Ctrl+B</CommandShortcut></CommandItem></CommandGroup>
 </CommandList></Command>}
function CommandGallery(){return <>
 {title('shadcn/ui · Command search')}{label(32,62,340,'Commands')}{label(400,62,340,'Filtered results')}
 <CommandFixture id="command" x={32} y={92} w={340} h={350}/><CommandFixture id="command-filtered" query="prof" x={400} y={92} w={340} h={174}/><CommandFixture id="command-empty" query="zzz" x={400} y={300} w={340} h={142}/>
 {footer('Search, use arrow keys, and press Enter to run a command.')}</>}
function PanelGallery({alert=false}:{alert?:boolean}){return <>
 {title('shadcn/ui · Sheets and alert dialogs')}
 <Button variant="outline" style={place(32,80,160,36)}>{alert?'Delete account':'Edit profile'}</Button>
 {footer('Modal panels retain focus and follow the viewport.')}
 {alert?<AlertDialog defaultOpen><AlertDialogContent data-id="alert-panel" onOpenAutoFocus={e=>e.preventDefault()}><AlertDialogHeader><AlertDialogTitle>Are you absolutely sure?</AlertDialogTitle><AlertDialogDescription>This action cannot be undone. This will permanently delete your account and remove your data from our servers.</AlertDialogDescription></AlertDialogHeader><AlertDialogFooter><AlertDialogCancel style={{width:80}}>Cancel</AlertDialogCancel><AlertDialogAction style={{width:96}}>Continue</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog>:
 <Sheet defaultOpen><SheetContent data-id="sheet-panel" onOpenAutoFocus={e=>e.preventDefault()}><SheetHeader><SheetTitle>Edit profile</SheetTitle><SheetDescription>Make changes to your profile here. Click save when you are done.</SheetDescription></SheetHeader><div style={{position:'absolute',left:0,top:128,width:'100%',padding:'0 16px',display:'flex',flexDirection:'column',gap:16}}>{[['Name','Lea'],['Username','@lea']].map(([name,value])=><div key={name} style={{display:'flex',flexDirection:'column',gap:8}}><Label style={{height:22}}>{name}</Label><Input defaultValue={value}/></div>)}</div><SheetFooter><Button>Save changes</Button><SheetClose asChild><Button variant="outline">Cancel</Button></SheetClose></SheetFooter></SheetContent></Sheet>}
 </>}
function StructureGallery(){return <>
 {title('shadcn/ui · Collapsible and resizable')}{label(32,62,340,'Preserved form state')}{label(400,62,340,'Resizable panels')}
 <Collapsible data-id="collapsible" defaultOpen style={{...place(32,92,340,350),display:'flex',flexDirection:'column',gap:12}}><CollapsibleTrigger asChild><Button variant="outline" style={{width:340}}>Project details</Button></CollapsibleTrigger><CollapsibleContent style={{display:'flex',flexDirection:'column',gap:12}}><Label style={{height:22}}>Name</Label><Input defaultValue="Native UI"/><Label style={{height:22}}>Notes</Label><Textarea defaultValue="State stays in Go when this section closes." style={{height:96}}/></CollapsibleContent></Collapsible>
 <ResizablePanelGroup orientation="horizontal" style={{...place(400,92,340,158),border:'1px solid var(--border)',borderRadius:8}}><ResizablePanel defaultSize="40%" minSize="15%"><div className="bg-muted" style={{height:'100%',display:'flex',alignItems:'center',justifyContent:'center'}}>Navigation</div></ResizablePanel><ResizableHandle withHandle/><ResizablePanel defaultSize="60%" minSize="20%"><div style={{height:'100%',display:'flex',alignItems:'center',justifyContent:'center'}}>Workspace</div></ResizablePanel></ResizablePanelGroup>
 <ResizablePanelGroup orientation="vertical" style={{...place(400,280,340,162),border:'1px solid var(--border)',borderRadius:8}}><ResizablePanel defaultSize="50%" minSize="20%"><div className="bg-muted" style={{height:'100%',display:'flex',alignItems:'center',justifyContent:'center'}}>Preview</div></ResizablePanel><ResizableHandle withHandle/><ResizablePanel defaultSize="50%" minSize="20%"><div style={{height:'100%',display:'flex',alignItems:'center',justifyContent:'center'}}>Inspector</div></ResizablePanel></ResizablePanelGroup>
 {footer('Collapse preserves values. Drag handles or use arrow keys.')}</>}
export const advancedScenes={command:<CommandGallery/>,sheet:<PanelGallery/>,alertdialog:<PanelGallery alert/>,structure:<StructureGallery/>}
