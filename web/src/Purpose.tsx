import {useEffect,useState} from 'react'
import {request} from './api'

export type Purpose=''|'home'|'classroom'

const choices:[Exclude<Purpose,''>,string,string][]=[
  ['home','At home','For my own children. Each child gets a profile with their own videos and limits.'],
  ['classroom','In a classroom','For a class. You set up classes, so students don’t need their own profiles.'],
]

// Used by the first setup step and by Setup choices, so both ask the same question the same way.
// Before the parent account exists there is nothing to save to, so `local` only reports the answer.
export function PurposeChoice({value,saved,onError,local}:{value:Purpose;saved:(p:Purpose)=>void;onError:(e:unknown)=>void;local?:boolean}){
  const [busy,setBusy]=useState(false)
  // The tick shows at once. If saving fails it goes back to the saved answer.
  const [shown,setShown]=useState<Purpose>(value)
  useEffect(()=>setShown(value),[value])
  async function choose(next:Exclude<Purpose,''>){
    if(next===value)return
    setShown(next)
    if(local){saved(next);return}
    setBusy(true)
    try{await request('admin/purpose','PUT',{purpose:next});saved(next)}catch(e){setShown(value);onError(e)}finally{setBusy(false)}
  }
  return <fieldset className="purpose-choice" disabled={busy}><legend className="visually-hidden">Where you’ll use FamilyTV</legend>
    {choices.map(([key,label,detail])=><label key={key}>
      <input type="radio" name="purpose" checked={shown===key} onChange={()=>void choose(key)}/>
      <span><strong>{label}</strong><span>{detail}</span></span>
    </label>)}
  </fieldset>
}
