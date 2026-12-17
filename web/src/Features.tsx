import {useEffect,useState} from 'react'
import {request} from './api'
import type {Purpose} from './Purpose'

export type Features={facts:boolean;games:boolean;together:boolean;lessons:boolean;youtube:boolean}
export const allFeatures:Features={facts:true,games:true,together:true,lessons:true,youtube:true}

// What a household starts with before it chooses. YouTube stays off until a parent asks for it.
export function suggestedFeatures(purpose:Purpose):Features{
  return {facts:true,games:true,together:purpose!=='classroom',lessons:purpose==='classroom',youtube:false}
}

export type Household={purpose:Purpose;features:Features;chosen:boolean}

// Where Montessori is used and what it does. The dashboard hides whatever is off.
// Until it loads, or for a household that set up before these choices existed, everything shows.
export function useHousehold(revision:number,signedIn:boolean):Household{
  const [household,setHousehold]=useState<Household>({purpose:'',features:allFeatures,chosen:false})
  useEffect(()=>{
    if(!signedIn)return
    let live=true
    request<{purpose?:Purpose;features?:Features;setup?:{features?:boolean}}>('admin').then(r=>{
      if(live)setHousehold({purpose:r.purpose||'',features:{...allFeatures,...r.features},chosen:Boolean(r.setup?.features)})
    }).catch(()=>{/* The rest of the dashboard shows connection problems. */})
    return ()=>{live=false}
  },[revision,signedIn])
  return household
}

// The dashboard setting shows what's chosen, and changes it with the same one-question-per-page setup.
export function SetupChoices({household,change}:{household:Household;change:()=>void}){
  const f=household.features
  const classroom=household.purpose==='classroom'
  const extras:[boolean,string][]=[[f.facts,'Fun facts'],[f.facts&&f.games,'Learning games'],classroom?[f.lessons,'Lessons']:[f.together,'Watch together'],[f.youtube,'Videos from YouTube']]
  return <details id="setup-choices"><summary className="setting-row"><span className="row-icon" aria-hidden="true">🧩</span><span className="row-text"><strong>Setup choices</strong><span>Home or classroom, and which extras show</span></span></summary><div className="setup-form">
    <p>{household.purpose==='classroom'?'Set up for a classroom.':household.purpose==='home'?'Set up for home.':'Not chosen yet.'} Changing these only changes what shows. Nothing you made is deleted.</p>
    <ul className="choice-summary">{extras.map(([on,label])=><li key={label} className={on?'on':''}><span aria-hidden="true">{on?'✓':'–'}</span> {label}: {on?'on':'off'}</li>)}</ul>
    <button className="primary" type="button" onClick={change}>Change setup choices</button>
  </div></details>
}
