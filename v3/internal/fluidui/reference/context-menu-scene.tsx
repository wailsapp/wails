import React from 'react'
import {
  ContextMenu,ContextMenuTrigger,ContextMenuContent,ContextMenuItem,
  ContextMenuCheckboxItem,ContextMenuRadioGroup,ContextMenuRadioItem,
  ContextMenuLabel,ContextMenuSeparator,ContextMenuSub,ContextMenuSubTrigger,
  ContextMenuSubContent,
} from './generated/context-menu'
import {Label} from './generated/label'
import {Card} from './generated/card'

const place=(x:number,y:number,w:number,h:number):React.CSSProperties=>({position:'absolute',left:x,top:y,width:w,height:h})

export function ContextMenuScene(){return <>
  <div style={{...place(32,24,708,28),display:'flex',alignItems:'center',fontSize:22,fontWeight:600}}>shadcn/ui · Go context menus</div>
  <ContextMenu>
    <ContextMenuTrigger data-id="contextmenu-target" className="flex items-center justify-center rounded-md border text-muted-foreground" style={place(32,92,300,180)}>Right-click here</ContextMenuTrigger>
    <ContextMenuContent data-id="contextmenu-popup" style={{width:240}}>
      <ContextMenuLabel inset>Workspace</ContextMenuLabel>
      <ContextMenuItem inset>Back</ContextMenuItem>
      <ContextMenuItem inset disabled>Forward</ContextMenuItem>
      <ContextMenuSeparator/>
      <ContextMenuCheckboxItem checked>Show bookmarks</ContextMenuCheckboxItem>
      <ContextMenuSub>
        <ContextMenuSubTrigger data-id="contextmenu-more" inset>More tools</ContextMenuSubTrigger>
        <ContextMenuSubContent data-id="contextmenu-submenu" style={{width:196}}>
          <ContextMenuItem>Save page as…</ContextMenuItem>
          <ContextMenuItem>Create shortcut…</ContextMenuItem>
          <ContextMenuSeparator/>
          <ContextMenuSub>
            <ContextMenuSubTrigger>Developer tools</ContextMenuSubTrigger>
            <ContextMenuSubContent>
              <ContextMenuItem>Inspect</ContextMenuItem>
              <ContextMenuItem>View source</ContextMenuItem>
            </ContextMenuSubContent>
          </ContextMenuSub>
        </ContextMenuSubContent>
      </ContextMenuSub>
      <ContextMenuSeparator/>
      <ContextMenuRadioGroup value="personal">
        <ContextMenuRadioItem value="personal">Personal</ContextMenuRadioItem>
        <ContextMenuRadioItem value="team">Team</ContextMenuRadioItem>
      </ContextMenuRadioGroup>
      <ContextMenuSeparator/>
      <ContextMenuItem inset variant="destructive">Delete workspace</ContextMenuItem>
    </ContextMenuContent>
  </ContextMenu>
  <Card style={place(32,494,708,110)}/>
  <Label style={place(56,514,660,22)}>Go events</Label>
  <div className="text-muted-foreground" style={{...place(56,546,660,26),display:'flex',alignItems:'center'}}>Right-click, use Shift+F10, or explore nested actions.</div>
</>}
