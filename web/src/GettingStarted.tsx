import {useEffect, useState} from 'react'
import {request} from './api'
import type {Purpose} from './Purpose'
import {firstOpenStep,setupSteps,stepCount,stepDone,type Setup} from './SetupGuide'

// A short reminder of what's left to set up, with one way back into the guide. It hides itself once everything is done.
export default function GettingStarted({revision,purpose,open}:{revision:number;purpose:Purpose;open:(step:number)=>void}){
  const [setup,setSetup]=useState<Setup>()
  useEffect(()=>{
    let active=true
    let timer:ReturnType<typeof setTimeout>
    async function load(){
      try{
        const result=await request<{setup:Setup}>('admin')
        if(!active)return
        setSetup(result.setup)
        // A screen pairs from the TV itself, so look again until one shows up.
        if(firstOpenStep(result.setup)<stepCount)timer=setTimeout(load,10000)
      }catch{ /* The rest of the dashboard shows connection problems. */ }
    }
    void load()
    return ()=>{active=false;clearTimeout(timer)}
  },[revision])
  if(!setup)return null
  const next=firstOpenStep(setup)
  if(next>=stepCount)return null
  const labels=setupSteps(purpose)
  const done=labels.filter((_,i)=>stepDone(setup,i)).length
  return <nav aria-labelledby="getting-started" className="getting-started">
    <div>
      <h2 id="getting-started">Setup</h2>
      <p>{done} of {stepCount} steps done · Next: {labels[next]}</p>
      <progress max={stepCount} value={done} aria-label="Setup progress"/>
    </div>
    <button className="primary" onClick={()=>open(next)}>Continue setup</button>
  </nav>
}
