import {useEffect,useState} from 'react'
import {ApiError,errorMessage,request} from './api'

export type Purpose=''|'home'|'classroom'

// Home or classroom only decides which parts of the dashboard show. Empty means not chosen yet, and everything shows.
export function usePurpose(revision:number,signedIn:boolean){
  const [purpose,setPurpose]=useState<Purpose>('')
  useEffect(()=>{
    if(!signedIn)return
    let live=true
    request<{purpose?:Purpose}>('admin').then(r=>{if(live)setPurpose(r.purpose||'')}).catch(()=>{/* The rest of the dashboard shows connection problems. */})
    return ()=>{live=false}
  },[revision,signedIn])
  return purpose
}

const choices:[Exclude<Purpose,''>,string,string][]=[
  ['home','At home','For my own children. Classroom tools stay hidden.'],
  ['classroom','In a classroom','Adds classroom profiles, lessons and team scores for a class.'],
]

// Used by the first setup step and by the dashboard setting, so both ask the same question the same way.
export function PurposeChoice({value,saved,onError}:{value:Purpose;saved:(p:Purpose)=>void;onError:(e:unknown)=>void}){
  const [busy,setBusy]=useState(false)
  // The tick shows at once. If saving fails it goes back to the saved answer.
  const [shown,setShown]=useState<Purpose>(value)
  useEffect(()=>setShown(value),[value])
  async function choose(next:Exclude<Purpose,''>){
    if(next===value)return
    setShown(next);setBusy(true)
    try{await request('admin/purpose','PUT',{purpose:next});saved(next)}catch(e){setShown(value);onError(e)}finally{setBusy(false)}
  }
  return <fieldset className="purpose-choice" disabled={busy}><legend className="visually-hidden">Where you’ll use FamilyTV</legend>
    {choices.map(([key,label,detail])=><label key={key}>
      <input type="radio" name="purpose" checked={shown===key} onChange={()=>void choose(key)}/>
      <span><strong>{label}</strong><span>{detail}</span></span>
    </label>)}
  </fieldset>
}

// The dashboard setting, for changing the setup answer later.
export function PurposeSetting({purpose,onExpired,onSaved}:{purpose:Purpose;onExpired:()=>void;onSaved:()=>void}){
  const [message,setMessage]=useState('')
  return <details id="purpose-settings"><summary>Where you use FamilyTV</summary><div className="setup-form">
    <p>This only changes what the dashboard shows. Nothing you made is deleted.</p>
    <PurposeChoice value={purpose} saved={p=>{setMessage(p==='home'?'Saved. Classroom tools are hidden.':'Saved. Classroom tools are showing.');onSaved()}} onError={e=>{
      if(e instanceof ApiError&&e.status===401)onExpired()
      else setMessage(errorMessage(e))
    }}/>
    {message&&<p role="status">{message}</p>}
  </div></details>
}
