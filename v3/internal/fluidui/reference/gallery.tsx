import {TabsBehaviorScene} from './tabs-behavior-scene'
import {CarouselSizingScene} from './carousel-sizing-scene'
import {CalendarNavigationScene} from './calendar-navigation-scene'
import {TooltipContentScene} from './tooltip-content-scene'
import {PopoverPlacementScene} from './popover-placement-scene'
import {SelectTypeaheadScene} from './select-typeahead-scene'
import {DialogPlacementScene} from './dialog-placement-scene'
import {TooltipPlacementScene} from './tooltip-placement-scene'
import {TooltipInteractionScene} from './tooltip-interaction-scene'
import {CalendarDirectionScene} from './calendar-direction-scene'
import {CalendarFormattingScene} from './calendar-formatting-scene'
import {CalendarVariantsScene} from './calendar-variants-scene'
import React from 'react'
import {advancedScenes} from './advanced-scenes'
import {InputOTPScene} from './input-otp-scene'
import {InputGroupScene} from './input-group-scene'
import {HoverCardScene} from './hover-card-scene'
import {ButtonGroupScene} from './button-group-scene'
import {ComboboxScene} from './combobox-scene'
import {ContextMenuScene} from './context-menu-scene'
import {createRoot} from 'react-dom/client'
import {Calendar} from './generated/calendar'
import {CalendarIcon} from 'lucide-react'
import {Button} from './generated/button'
import {Badge} from './generated/badge'
import {Checkbox} from './generated/checkbox'
import {Switch} from './generated/switch'
import {Input} from './generated/input'
import {Slider} from './generated/slider'
import {Progress} from './generated/progress'
import {Separator} from './generated/separator'
import {Card} from './generated/card'
import {Label} from './generated/label'
import {Toggle} from './generated/toggle'
import {Tabs,TabsList,TabsTrigger,TabsContent} from './generated/tabs'
import {Accordion,AccordionItem,AccordionTrigger,AccordionContent} from './generated/accordion'
import {RadioGroup,RadioGroupItem} from './generated/radio-group'
import {Textarea} from './generated/textarea'
import {Select,SelectContent,SelectItem,SelectTrigger,SelectValue} from './generated/select'
import {Kbd} from './generated/kbd'
import {Spinner} from './generated/spinner'
import {Empty,EmptyHeader,EmptyMedia,EmptyTitle,EmptyDescription} from './generated/empty'
import {AspectRatio} from './generated/aspect-ratio'
import {Carousel,CarouselContent,CarouselItem,CarouselPrevious,CarouselNext} from './generated/carousel'
import {Item,ItemMedia,ItemContent,ItemTitle,ItemDescription} from './generated/item'

const place=(x:number,y:number,w:number,h:number):React.CSSProperties=>({position:'absolute',left:x,top:y,width:w,height:h})
const variants=['default','secondary','outline','destructive','ghost','link'] as const
const label=(x:number,y:number,w:number,text:string)=><Label style={place(x,y,w,22)}>{text}</Label>
function Gallery(){return <>
  <div style={{...place(32,24,708,28),display:'flex',alignItems:'center',fontSize:22,fontWeight:600}}>shadcn/ui · Go + Ebitengine</div>
  {variants.map((v,i)=><Button key={v} data-id={v} variant={v} style={place(32+i*120,80,108,36)}>{v}</Button>)}
  <Separator style={place(32,140,708,1)}/>
  <Checkbox data-id="checkbox" style={place(32,174,16,16)}/>{label(56,171,130,'Accept terms')}
  <Checkbox data-id="checked" defaultChecked style={place(200,174,16,16)}/>{label(224,171,130,'Checked')}
  <Switch data-id="switch" style={place(400,173,32,18.4)}/>{label(444,171,130,'Notifications')}
  <Switch data-id="switch-on" defaultChecked style={place(568,173,32,18.4)}/>{label(612,171,130,'Enabled')}
  {label(32,218,340,'Name')}{label(400,218,340,'Email')}
  <Input data-id="name" placeholder="Your name" style={place(32,248,340,36)}/>
  <Input data-id="email" defaultValue="hello@example.com" style={place(400,248,340,36)}/>
  {label(32,306,340,'Volume')}
  <Slider data-id="volume" defaultValue={[40]} min={0} max={100} step={1} style={place(32,340,340,20)}/>
  <Toggle data-id="toggle" variant="outline" style={place(400,332,108,36)}>Toggle</Toggle>
  <Button disabled style={place(536,332,108,36)}>Disabled</Button>
  <Progress value={40} style={place(32,400,708,8)}/>
  {variants.slice(0,4).map((v,i)=><Badge key={v} variant={v} style={place(32+i*108,440,96,22)}>{v}</Badge>)}
  <Card style={place(32,494,708,110)}/>
  {label(56,514,660,'Go events')}
  <div className="text-muted-foreground" style={{...place(56,546,660,26),display:'flex',alignItems:'center'}}>Click a control or use Tab, Space and arrow keys.</div>
</>}
function GroupsGallery(){return <>
  <div style={{...place(32,24,708,28),display:'flex',alignItems:'center',fontSize:22,fontWeight:600}}>shadcn/ui · Go groups and text</div>
  <Tabs defaultValue="account">
    <TabsList style={place(32,80,306,36)}>
      <TabsTrigger data-id="account" value="account" style={place(3,3.5,100,29)}>Account</TabsTrigger>
      <TabsTrigger data-id="password" value="password" style={place(103,3.5,100,29)}>Password</TabsTrigger>
      <TabsTrigger data-id="tab-disabled" disabled value="disabled" style={place(203,3.5,100,29)}>Disabled</TabsTrigger>
    </TabsList>
    <TabsContent value="account" style={{...place(32,128,708,40),display:'flex',alignItems:'center'}}>Account settings respond to Go selection events.</TabsContent>
    <TabsContent value="password" style={{...place(32,128,708,40),display:'flex',alignItems:'center'}}>Password settings respond to Go selection events.</TabsContent>
  </Tabs>
  {label(32,176,340,'Plan')}
  <RadioGroup defaultValue="Personal">
    {['Personal','Team','Enterprise'].map((v,i)=><React.Fragment key={v}>
      <RadioGroupItem data-id={'plan-'+v} value={v} disabled={i===2} style={place(32+i*168,210,16,16)}/>
      {label(56+i*168,207,140,v)}
    </React.Fragment>)}
  </RadioGroup>
  <Accordion type="single" collapsible defaultValue="one" style={{position:'absolute',left:32,top:256,width:340}}>
    <AccordionItem value="one">
      <AccordionTrigger data-id="faq-one" style={{height:52}}>Can Go handle events?</AccordionTrigger>
      <AccordionContent>Yes. Callbacks receive the updated value.</AccordionContent>
    </AccordionItem>
    <AccordionItem value="two">
      <AccordionTrigger data-id="faq-two" style={{height:52}}>Does this use a webview?</AccordionTrigger>
      <AccordionContent>No. Ebitengine presents the native surface.</AccordionContent>
    </AccordionItem>
  </Accordion>
  {label(400,220,340,'Notes')}
  <Textarea data-id="notes" defaultValue={'Go receives each edit.\nMultiline text stays in Go.'} style={place(400,250,340,128)}/>
  {label(400,386,340,'Message')}
  <Textarea data-id="notes-empty" placeholder="Write a message..." style={place(400,408,340,64)}/>
  <Card style={place(32,494,708,110)}/>
  {label(56,514,660,'Go events')}
  <div className="text-muted-foreground" style={{...place(56,546,660,26),display:'flex',alignItems:'center'}}>Arrow keys select a group. Enter adds a new line.</div>
</>}
const view=new URLSearchParams(window.location.search).get('view')
function SelectionGallery(){
  const options=[['go','Go'],['rust','Rust'],['typescript','TypeScript'],['python','Python']]
  const select=({id,x,y,w,value,disabled=false,open=false}:{id:string,x:number,y:number,w:number,value?:string,disabled?:boolean,open?:boolean})=><Select defaultValue={value} disabled={disabled} defaultOpen={open}>
    <SelectTrigger data-id={id} style={place(x,y,w,36)}><SelectValue placeholder="Choose a language"/></SelectTrigger>
    <SelectContent position="popper" align="start">
      {options.map(([value,label])=><SelectItem key={value} value={value} disabled={value==='typescript'}>{label}</SelectItem>)}
    </SelectContent>
  </Select>
  return <>
    <div style={{...place(32,24,708,28),display:'flex',alignItems:'center',fontSize:22,fontWeight:600}}>shadcn/ui · Go selection</div>
    {label(32,70,220,'Language')}{label(284,70,220,'Placeholder')}{label(536,70,204,'Disabled')}
    {select({id:'language',x:32,y:100,w:220,value:'go'})}{select({id:'placeholder',x:284,y:100,w:220})}{select({id:'disabled-select',x:536,y:100,w:204,value:'go',disabled:true})}
    {label(32,182,220,'Open menu')}{select({id:'open-select',x:32,y:212,w:220,value:'rust',open:true})}
    <Card style={place(32,494,708,110)}/>{label(56,514,660,'Go events')}
    <div className="text-muted-foreground" style={{...place(56,546,660,26),display:'flex',alignItems:'center'}}>Choose a language. Go receives its value.</div>
  </>
}
import {ScrollArea,ScrollBar} from './generated/scroll-area'
import {Avatar,AvatarFallback,AvatarImage} from './generated/avatar'
import {BreadcrumbLink,BreadcrumbPage} from './generated/breadcrumb'
import {PaginationLink} from './generated/pagination'
import {ToggleGroup,ToggleGroupItem} from './generated/toggle-group'
import {Table,TableHeader,TableBody,TableRow,TableHead,TableCell} from './generated/table'
import {Alert,AlertTitle,AlertDescription} from './generated/alert'
import {Popover,PopoverTrigger,PopoverContent,PopoverTitle,PopoverDescription} from './generated/popover'
import {Dialog,DialogTrigger,DialogContent,DialogTitle,DialogDescription} from './generated/dialog'
import {TooltipProvider,Tooltip,TooltipTrigger,TooltipContent} from './generated/tooltip'
import {DropdownMenu,DropdownMenuTrigger,DropdownMenuContent,DropdownMenuLabel,DropdownMenuItem,DropdownMenuCheckboxItem,DropdownMenuRadioGroup,DropdownMenuRadioItem,DropdownMenuSeparator} from './generated/dropdown-menu'
import {Info,ChevronRight} from 'lucide-react'
const title=(s:string)=><div style={{...place(32,24,708,28),display:'flex',alignItems:'center',fontSize:22,fontWeight:600}}>{s}</div>
const footer=(s:string)=><><Card style={place(32,494,708,110)}/>{label(56,514,660,'Go events')}<div className="text-muted-foreground" style={{...place(56,546,660,26),display:'flex',alignItems:'center'}}>{s}</div></>
function ScrollGallery(){return <>
 {title('shadcn/ui · Go scroll areas')}
 <ScrollArea data-id="vertical" type="always" className="rounded-md border" style={place(32,92,340,332)}>
  <div style={{position:'relative',width:338,height:728}}>{label(16,12,280,'Components')}{Array.from({length:12},(_,i)=><Button key={i} variant={(['default','secondary','outline','ghost'] as const)[i%4]} style={place(16,52+i*52,296,36)}>Component {String(i+1).padStart(2,'0')}</Button>)}</div>
 </ScrollArea>
 <ScrollArea data-id="horizontal" type="always" className="rounded-md border" style={place(400,92,340,164)}>
  <div style={{position:'relative',width:864,height:162}}>{Array.from({length:4},(_,i)=><React.Fragment key={i}><Card style={place(16+i*212,16,196,128)}/>{label(32+i*212,40,164,'Card '+(i+1))}</React.Fragment>)}</div><ScrollBar orientation="horizontal"/>
 </ScrollArea>
 <ScrollArea data-id="nested-outer" type="always" className="rounded-md border" style={place(400,292,340,132)}>
  <div style={{position:'relative',width:338,height:260}}><ScrollArea data-id="nested-inner" type="always" className="rounded-md border" style={place(16,16,300,160)}><div style={{position:'relative',width:298,height:480}}>{Array.from({length:8},(_,i)=><Button key={i} variant="outline" style={place(12,12+i*52,264,36)}>Nested action {i+1}</Button>)}</div></ScrollArea></div>
 </ScrollArea>
 {footer('Wheel, drag a scrollbar or use Page Up / Page Down.')}
 </>}
function VarietyGallery(){const rows=['Button','Select','Scroll area','Dialog','Popover','Tooltip','Alert','Table','Avatar','Pagination'];return <>
 {title('shadcn/ui · Go component variety')}
 <BreadcrumbLink className="text-muted-foreground" href="#" style={place(32,72,50,20)}>Home</BreadcrumbLink><ChevronRight className="text-muted-foreground" style={place(84,75,14,14)}/><BreadcrumbLink className="text-muted-foreground" href="#" style={place(106,72,104,20)}>Components</BreadcrumbLink><ChevronRight className="text-muted-foreground" style={place(212,75,14,14)}/><BreadcrumbPage style={place(234,72,104,20)}>Examples</BreadcrumbPage>
 {['AL','GO','NY'].map((v,i)=><Avatar key={v} size={i===0?'sm':i===2?'lg':'default'} style={place(552+i*72,68,24+i*8,24+i*8)}><AvatarFallback>{v}</AvatarFallback></Avatar>)}
 {[false,true].map((bad,i)=><Alert key={i} variant={bad?'destructive':'default'} style={place(32+i*368,116,340,88)}><Info/><AlertTitle>{bad?'Could not save':'Changes saved'}</AlertTitle><AlertDescription>{bad?'Check the fields and try again.':'Your settings are ready to use.'}</AlertDescription></Alert>)}
 {label(32,218,340,'Formatting')}{label(400,218,340,'Pages')}
 <ToggleGroup type="multiple" defaultValue={['Bold']} variant="outline" spacing={2} style={place(32,248,316,36)}>{['Bold','Italic','Underline'].map((s,i)=><ToggleGroupItem key={s} value={s} style={place(i*108,0,100,36)}>{s}</ToggleGroupItem>)}</ToggleGroup>
 {Array.from({length:5},(_,i)=><PaginationLink key={i} href="#" isActive={i===1} style={place(472+i*40,248,36,36)}>{i+1}</PaginationLink>)}
 {label(32,302,708,'Scrollable table')}
 <ScrollArea data-id="table-scroll" type="always" className="rounded-md border" style={place(32,332,708,132)}><Table style={{width:706,tableLayout:'fixed'}}><colgroup>{[220,180,170,136].map((w,i)=><col key={i} style={{width:w}}/>)}</colgroup><TableHeader><TableRow>{['Component','Status','Theme','Count'].map((s,i)=><TableHead key={i} className={i===3?'text-right':''}>{s}</TableHead>)}</TableRow></TableHeader><TableBody>{rows.map((s,i)=><TableRow key={s}><TableCell>{s}</TableCell><TableCell>Available</TableCell><TableCell>Light + dark</TableCell><TableCell className="text-right">{i+1}</TableCell></TableRow>)}</TableBody></Table></ScrollArea>
 {footer('New components keep state and events in Go.')}
 </>}
function OverlaysGallery({dialog=false}:{dialog?:boolean}){return <>
 {title('shadcn/ui · Go overlays')}
 <Popover defaultOpen={!dialog}><PopoverTrigger asChild><Button data-id="popover-trigger" variant="outline" style={place(32,96,220,36)}>Open popover</Button></PopoverTrigger><PopoverContent align="start" onOpenAutoFocus={e=>e.preventDefault()} style={{width:288,height:252}}><PopoverTitle style={place(17,17,254,20)}>Dimensions</PopoverTitle><PopoverDescription style={place(17,41,254,20)}>Set the dimensions for this view.</PopoverDescription>{label(17,80,72,'Width')}<Input style={place(101,73,170,36)} defaultValue="100%"/>{label(17,132,72,'Height')}<Input style={place(101,125,170,36)} defaultValue="300px"/><Switch defaultChecked style={place(17,192,32,18.390625)}/>{label(61,189,204,'Automatic sizing')}</PopoverContent></Popover>
 <Dialog defaultOpen={dialog}><DialogTrigger asChild><Button data-id="dialog-trigger" variant="outline" style={place(400,96,200,36)}>Edit profile</Button></DialogTrigger><DialogContent onOpenAutoFocus={e=>e.preventDefault()} style={{height:264}}><DialogTitle style={place(25,25,462,18)}>Edit profile</DialogTitle><DialogDescription style={place(25,51,462,20)}>Make changes to your profile here.</DialogDescription><Input defaultValue="Alex Lee" style={place(25,85,462,36)}/><Input defaultValue="alex@example.com" style={place(25,137,462,36)}/><Button style={place(379,203,108,36)}>Save changes</Button></DialogContent></Dialog>
 <TooltipProvider><Tooltip><TooltipTrigger asChild><Button data-id="tip" variant="outline" style={place(552,444,188,36)}>Hover for help</Button></TooltipTrigger><TooltipContent side="top" sideOffset={8} style={{width:136}}>Helpful Go hint</TooltipContent></Tooltip></TooltipProvider>
 {footer('Escape dismisses overlays. Go receives each edit.')}
 </>}
function MenuGallery(){return <>
 {title('shadcn/ui · Go menus')}
 <DropdownMenu defaultOpen><DropdownMenuTrigger asChild><Button data-id="actions" variant="outline" style={place(32,96,220,36)}>Workspace actions</Button></DropdownMenuTrigger><DropdownMenuContent align="start" onOpenAutoFocus={e=>e.preventDefault()} style={{width:260}}><DropdownMenuLabel>Workspace</DropdownMenuLabel><DropdownMenuItem>Edit profile</DropdownMenuItem><DropdownMenuCheckboxItem checked>Notifications</DropdownMenuCheckboxItem><DropdownMenuSeparator/><DropdownMenuRadioGroup value="personal"><DropdownMenuRadioItem value="personal">Personal</DropdownMenuRadioItem><DropdownMenuRadioItem value="team">Team</DropdownMenuRadioItem></DropdownMenuRadioGroup><DropdownMenuSeparator/><DropdownMenuItem disabled>Archive</DropdownMenuItem><DropdownMenuItem variant="destructive">Delete workspace</DropdownMenuItem></DropdownMenuContent></DropdownMenu>
 {footer('Actions and checkable menu items emit Go events.')}
 </>}
function ContentGallery(){return <>
 {title('shadcn/ui · Go content components')}
 {label(32,62,340,'Keyboard shortcuts')}{label(400,62,340,'Loading')}
 <Kbd data-id="key-control" style={place(32,92,36,20)}>Ctrl</Kbd><Kbd style={place(72,92,20,20)}>K</Kbd><Kbd style={place(108,92,40,20)}>Enter</Kbd>
 <Spinner style={{...place(400,92,16,16),animation:'none'}}/><Spinner style={{...place(440,88,24,24),animation:'none',transform:'rotate(90deg)'}}/>
 <Empty data-id="empty" style={place(32,144,340,232)}><EmptyHeader><EmptyMedia variant="icon"><Info/></EmptyMedia><EmptyTitle>No items yet</EmptyTitle><EmptyDescription>Start by adding your first item.</EmptyDescription></EmptyHeader></Empty>
 <Empty style={place(400,144,340,232)}><EmptyHeader><EmptyTitle>No results</EmptyTitle><EmptyDescription>Try a different search.</EmptyDescription></EmptyHeader></Empty>
 <Item variant="outline" style={place(32,394,340,80)}><ItemMedia variant="icon"><Info/></ItemMedia><ItemContent><ItemTitle>Workspace ready</ItemTitle><ItemDescription>Your settings are saved.</ItemDescription></ItemContent></Item>
 <Item variant="muted" style={place(400,394,340,80)}><ItemContent><ItemTitle>New notification</ItemTitle><ItemDescription>A teammate joined your workspace.</ItemDescription></ItemContent></Item>
 {footer('Keyboard hints, loading, empty states and list items.')}
 </>}
function MediaGallery(){const names=['copper','sage','indigo'];return <>
 {title('shadcn/ui · Images and carousels')}
 {label(32,62,340,'Image avatars and transparency')}{label(400,62,340,'Aspect ratio · 16:9')}
 {names.map((name,i)=>{const size=[24,32,40][i];return <Avatar key={name} size={i===0?'sm':i===2?'lg':'default'} style={place(32+i*56,108-size/2,size,size)}><AvatarImage src={'/assets/media/'+name+'.png'} alt={name} style={{objectFit:'cover'}}/><AvatarFallback>AL</AvatarFallback></Avatar>})}
 <Avatar style={place(200,92,32,32)}><AvatarFallback>GO</AvatarFallback></Avatar>
 <img src="/assets/media/alpha.png" alt="Alpha blending sample" style={place(260,76,64,64)}/>
 {label(32,146,340,'Image fitting')}
 {(['contain','cover','fill'] as const).map((fit,i)=><React.Fragment key={fit}><img src="/assets/media/copper.png" alt={fit} style={{...place(32+i*112,174,96,80),objectFit:fit,borderRadius:6}}/>{label(32+i*112,258,96,fit[0].toUpperCase()+fit.slice(1))}</React.Fragment>)}
 <div style={place(400,92,320,180)}><AspectRatio data-id="aspect-image" ratio={16/9}><img src="/assets/media/sage.png" alt="Sage landscape" style={{width:'100%',height:'100%',objectFit:'cover',borderRadius:6}}/></AspectRatio></div>
 {label(32,286,340,'Horizontal carousel')}{label(400,286,340,'Vertical carousel')}
 <Carousel opts={{duration:0}} style={place(80,318,272,153)}><CarouselContent>{names.map(name=><CarouselItem key={name}><img src={'/assets/media/'+name+'.png'} alt={name} style={{width:272,height:153,objectFit:'cover',borderRadius:6}}/></CarouselItem>)}</CarouselContent><CarouselPrevious/><CarouselNext/></Carousel>
 <Carousel orientation="vertical" opts={{loop:true,startIndex:1,duration:0}} style={place(508,350,112,64)}><CarouselContent style={{height:80}}>{names.map(name=><CarouselItem key={name}><img src={'/assets/media/'+name+'.png'} alt={name} style={{width:112,height:64,objectFit:'cover',borderRadius:6}}/></CarouselItem>)}</CarouselContent><CarouselPrevious/><CarouselNext/></Carousel>
 {footer('Arrow keys, buttons or a pointer swipe change slides.')}
 </>}
function CalendarGallery(){return <>
 {title('shadcn/ui · Calendars and date pickers')}
 {label(32,62,320,'Single date')}{label(300,62,248,'Date range')}{label(568,62,172,'Date picker')}
 <Calendar data-id="calendar-single" mode="single" month={new Date(2026,9,1)} today={new Date(2026,9,4)} selected={new Date(2026,9,15)} style={{position:'absolute',left:32,top:92}}/>
 <Calendar data-id="calendar-range" mode="range" month={new Date(2026,9,1)} today={new Date(2026,9,4)} selected={{from:new Date(2026,9,12),to:new Date(2026,9,18)}} style={{position:'absolute',left:300,top:92}}/>
 <Button data-id="date-picker" variant="outline" className="justify-start font-normal text-muted-foreground" style={place(568,100,172,36)}><CalendarIcon style={{marginRight:0}}/>Pick a date</Button>
 {footer('Choose a day or range. Arrow keys and Page Up/Down navigate.')}
 </>}
const scenes:any={...advancedScenes,tooltipcontent:<TooltipContentScene/>,calendardirection:<CalendarDirectionScene/>,tooltipinteraction:<TooltipInteractionScene/>,tooltipplacement:<TooltipPlacementScene/>,dialogplacement:<DialogPlacementScene/>,selecttypeahead:<SelectTypeaheadScene/>,popoverplacement:<PopoverPlacementScene/>,contextmenu:<ContextMenuScene/>,combobox:<ComboboxScene/>,otp:<InputOTPScene/>,inputgroup:<InputGroupScene/>,hovercard:<HoverCardScene/>,buttongroup:<ButtonGroupScene/>,controls:<Gallery/>,groups:<GroupsGallery/>,selection:<SelectionGallery/>,scroll:<ScrollGallery/>,variety:<VarietyGallery/>,overlays:<OverlaysGallery/>,dialog:<OverlaysGallery dialog/>,menus:<MenuGallery/>,content:<ContentGallery/>,media:<MediaGallery/>,calendar:<CalendarGallery/>}
scenes.carouselsizing=<CarouselSizingScene/>
scenes.calendarnavigation=<CalendarNavigationScene/>
scenes.calendarformatting=<CalendarFormattingScene/>
scenes.calendarvariants=<CalendarVariantsScene/>
scenes.tabsbehavior=<TabsBehaviorScene/>
createRoot(document.getElementById('root')!).render(scenes[view??'controls']??<Gallery/>)
