import React from 'react'
import {Tabs,TabsList,TabsTrigger,TabsContent} from './generated/tabs'
import {Input} from './generated/input'
import {Button} from './generated/button'

export function TabsBehaviorScene() {
  const params=new URLSearchParams(location.search)
  const orientation=params.get('orientation')==='vertical'?'vertical':'horizontal'
  const mode=params.get('mode')==='manual'?'manual':'automatic'
  const direction=params.get('direction')==='rtl'?'rtl':'ltr'
  const variant=params.get('variant')==='line'?'line':'default'
  const [value,setValue]=React.useState('a')
  return <div dir={direction} style={{position:'absolute',left:20,top:20,width:460}}>
    <Button data-id="before">Before</Button>
    <Tabs data-id="tabs" value={value} onValueChange={setValue} dir={direction}
      orientation={orientation} activationMode={mode} style={{height:220,marginTop:10}}>
      <TabsList data-id="list" variant={variant}>
        {['a','disabled','b','c'].map(id=><TabsTrigger data-id={'tab-'+id} key={id} value={id} disabled={id==='disabled'}>
          {{a:'Account',disabled:'Disabled',b:'Billing',c:'Security'}[id]}
        </TabsTrigger>)}
      </TabsList>
      {['a','b','c'].map(id=><TabsContent key={id} value={id} data-id={'panel-'+id}>
        <Input data-id={'input-'+id} defaultValue={'Draft '+id}/>
      </TabsContent>)}
    </Tabs>
    <Button data-id="after">After</Button>
  </div>
}
