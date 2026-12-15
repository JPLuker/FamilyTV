import {useEffect, useState} from 'react'
import {request} from './api'

type Setup={profiles:boolean;videos:boolean;approved:boolean;pin:boolean;screens:number}

// Open any folded section around a link's target so the link lands somewhere visible.
function reveal(href:string){
  let node=document.querySelector(href)?.parentElement
  if(document.querySelector(href) instanceof HTMLDetailsElement)(document.querySelector(href) as HTMLDetailsElement).open=true
  while(node){if(node instanceof HTMLDetailsElement)node.open=true;node=node.parentElement}
}

// A short list of what's left to set up. It hides itself once everything is done.
export default function GettingStarted({revision}:{revision:number}){
  const [setup,setSetup]=useState<Setup>()
  useEffect(()=>{
    let active=true
    let timer:ReturnType<typeof setTimeout>
    async function load(){
      try{
        const result=await request<{setup:Setup}>('admin')
        if(!active)return
        setSetup(result.setup)
        const s=result.setup
        // A screen pairs from the TV itself, so look again until one shows up.
        if(!(s.profiles&&s.approved&&s.pin&&s.screens>0))timer=setTimeout(load,10000)
      }catch{ /* The rest of the dashboard shows connection problems. */ }
    }
    void load()
    return ()=>{active=false;clearTimeout(timer)}
  },[revision])
  if(!setup)return null
  const steps:[boolean,string,string,string][]=[
    [setup.profiles,'#child-name','Create your first child profile','Pick a name and how they browse. Use Watch together later for siblings.'],
    [setup.videos,'#scan-library','Scan your media folder','FamilyTV lists the videos it finds. Nothing plays until you approve it.'],
    [setup.approved,'#approval-queue','Approve videos for a child','Open the approval queue and tick the videos each child may watch.'],
    [setup.pin,'#parent-pin-settings','Set a parent PIN','You type it on a TV to start a video, so it stays out of children’s reach.'],
    [setup.screens>0,'#household-devices','Link a TV or tablet','Open FamilyTV on the screen and enter the pairing code shown here.'],
  ]
  const done=steps.filter(([ok])=>ok).length
  if(done===steps.length)return null
  return <nav aria-labelledby="getting-started" className="getting-started">
    <h2 id="getting-started">Set up family viewing</h2>
    <p>{done} of {steps.length} steps done. When they’re all done, start a session from a child’s profile or with your PIN on the TV.</p>
    <ol>{steps.map(([ok,href,label,help])=><li key={href} className={ok?'done':undefined}>
      {ok?<span><span aria-hidden="true">✓ </span>{label}<span className="visually-hidden"> (done)</span></span>:<a href={href} onClick={()=>reveal(href)}>{label}</a>}
      {!ok&&<span className="step-help">{help}</span>}
    </li>)}</ol>
    <details><summary>Choosing what works for your family</summary>
      <p>Think about what your child enjoys, what they watch, and what helps them settle afterward. Decide what you want to leave time for and talk together about what you watched.</p>
      <a href="https://www.aap.org/en/patient-care/media-and-children/center-of-excellence-on-social-media-and-youth-mental-health/5-cs-quick-guide/">American Academy of Pediatrics guide to the 5 Cs</a>
    </details>
  </nav>
}
