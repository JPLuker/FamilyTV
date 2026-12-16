import {useCallback,useEffect,useState} from 'react'
import {ApiError,errorMessage,request} from './api'
import {avatars} from './avatars'
import {Scanner} from './CatalogTools'
import type {ReviewedMedia} from './MediaReview'
import PhoneLink from './PhoneLink'
import {PurposeChoice,type Purpose} from './Purpose'

export type Setup={purpose:boolean;profiles:boolean;videos:boolean;approved:boolean;pin:boolean;screens:number}
type Child={id:string;name:string;kind?:string;avatar?:string}

export const setupSteps=['Where will you use FamilyTV?','Add a child','Find your videos','Choose what they can watch','Set a parent PIN','Link a TV or tablet'] as const
export function stepDone(setup:Setup,index:number){
  return [setup.purpose,setup.profiles,setup.videos,setup.approved,setup.pin,setup.screens>0][index]
}
export function firstOpenStep(setup:Setup){
  const index=setupSteps.findIndex((_,i)=>!stepDone(setup,i))
  return index<0?setupSteps.length:index
}

const navigationModes:[string,string][]=[['visual','Pictures'],['visual-text','Pictures and text'],['text','Text']]

// Adds family profiles with the three choices that matter on day one. Everything else waits in the dashboard.
function ChildStep({children,added,onError}:{children:Child[];added:()=>void;onError:(e:unknown)=>void}){
  const [name,setName]=useState('')
  const [avatar,setAvatar]=useState('star')
  const [navigation,setNavigation]=useState('visual')
  const [busy,setBusy]=useState(false)
  async function save(e:React.FormEvent){
    e.preventDefault();setBusy(true)
    try{await request('profiles','POST',{name:name.trim(),avatar,navigation});setName('');added()}
    catch(error){onError(error)}finally{setBusy(false)}
  }
  const family=children.filter(c=>!c.kind)
  return <form onSubmit={save} className="setup-form">
    {family.length>0&&<ul className="setup-chips" aria-label="Children added">{family.map(c=><li key={c.id}><span aria-hidden="true">{avatars[c.avatar||'']} </span>{c.name}</li>)}</ul>}
    <label>Name<input id="setup-child-name" required maxLength={50} value={name} autoComplete="off" onChange={e=>setName(e.target.value)}/></label>
    <fieldset className="tile-choice"><legend>Picture</legend>
      {Object.entries(avatars).map(([key,symbol])=><label key={key}><input type="radio" name="avatar" checked={avatar===key} onChange={()=>setAvatar(key)}/><span aria-hidden="true">{symbol}</span><span className="visually-hidden">{key}</span></label>)}
    </fieldset>
    <fieldset className="segmented"><legend>Menus show</legend>
      {navigationModes.map(([value,label])=><label key={value}><input type="radio" name="navigation" checked={navigation===value} onChange={()=>setNavigation(value)}/><span>{label}</span></label>)}
    </fieldset>
    <button className="primary" disabled={busy||!name.trim()}>{family.length?'Add another child':'Add child'}</button>
  </form>
}

// One child at a time, so a parent never approves a video for the wrong child by accident.
function ApproveStep({children,changed,onError}:{children:Child[];changed:()=>void;onError:(e:unknown)=>void}){
  const family=children.filter(c=>c.kind!=='together')
  const [child,setChild]=useState(family[0]?.id||'')
  const [media,setMedia]=useState<ReviewedMedia[]>()
  const [chosen,setChosen]=useState<string[]>([])
  const [busy,setBusy]=useState(false)
  const [notice,setNotice]=useState('')
  const [revision,setRevision]=useState(0)
  useEffect(()=>{if(!family.some(c=>c.id===child))setChild(family[0]?.id||'')},[family,child])
  useEffect(()=>{
    let live=true
    request<{media:ReviewedMedia[]}>('media').then(r=>{if(live)setMedia(r.media)}).catch(e=>{if(live)onError(e)})
    return ()=>{live=false}
  },[revision,onError])
  if(!media)return <p role="status">Loading videos…</p>
  if(!family.length)return <p>Add a child first.</p>
  const waiting=media.filter(m=>!(m.review.profiles||[]).includes(child))
  const approved=media.length-waiting.length
  const name=family.find(c=>c.id===child)?.name||''
  async function approve(){
    setBusy(true);setNotice('')
    try{
      const result=await request<{changed:number}>('approvals','POST',{ids:chosen.slice(0,100),profile:child,action:'approve'})
      setNotice(`Approved ${result.changed} for ${name}.`);setChosen([]);setRevision(n=>n+1);changed()
    }catch(e){onError(e)}finally{setBusy(false)}
  }
  return <div className="setup-form">
    {family.length>1&&<fieldset className="segmented"><legend>Child</legend>
      {family.map(c=><label key={c.id}><input type="radio" name="approve-child" checked={child===c.id} onChange={()=>{setChosen([]);setNotice('');setChild(c.id)}}/><span>{c.name}</span></label>)}
    </fieldset>}
    <p className="setup-count">{approved} approved for {name}</p>
    {waiting.length===0?<p>Every video is approved for {name}.</p>:<fieldset disabled={busy} className="video-picks"><legend>Videos</legend>
      <button type="button" className="quiet" onClick={()=>setChosen(chosen.length?[]:waiting.slice(0,100).map(m=>m.id))}>{chosen.length?'Clear':'Select all'}</button>
      <ul>{waiting.map(m=><li key={m.id}><label className="toggle"><input type="checkbox" checked={chosen.includes(m.id)} disabled={!chosen.includes(m.id)&&chosen.length>=100} onChange={e=>setChosen(e.target.checked?[...chosen,m.id]:chosen.filter(id=>id!==m.id))}/><span>{m.title}{m.metadata.series&&<span className="hint"> · {m.metadata.series}{m.metadata.season||m.metadata.episode?` S${m.metadata.season}E${m.metadata.episode}`:''}</span>}</span></label></li>)}</ul>
    </fieldset>}
    {notice&&<p role="status">{notice}</p>}
    {waiting.length>0&&<button className="primary" disabled={busy||!chosen.length} onClick={approve}>{chosen.length?`Approve ${chosen.length} for ${name}`:'Approve'}</button>}
  </div>
}

function PinStep({saved,onError}:{saved:()=>void;onError:(e:unknown)=>void}){
  const [pin,setPin]=useState('')
  const [busy,setBusy]=useState(false)
  async function save(e:React.FormEvent){
    e.preventDefault();setBusy(true)
    try{await request('admin/pin','PUT',{pin});setPin('');saved()}catch(error){onError(error)}finally{setBusy(false)}
  }
  return <form onSubmit={save} className="setup-form">
    <label>PIN (6 to 12 digits)<input id="setup-pin" type="password" inputMode="numeric" autoComplete="new-password" required minLength={6} maxLength={12} pattern="[0-9]{6,12}" value={pin} onChange={e=>setPin(e.target.value)}/></label>
    <button className="primary" disabled={busy||!/^[0-9]{6,12}$/.test(pin)}>Save PIN</button>
  </form>
}

function ScreenStep({pin,screens,onError}:{pin:boolean;screens:number;onError:(e:unknown)=>void}){
  const [name,setName]=useState('')
  const [allowStart,setAllowStart]=useState(pin)
  const [code,setCode]=useState('')
  const [busy,setBusy]=useState(false)
  async function pair(e:React.FormEvent){
    e.preventDefault();setBusy(true)
    try{const result=await request<{code?:string}>('devices','POST',{name:name.trim(),allow_start:allowStart});setCode(result.code||'')}
    catch(error){onError(error)}finally{setBusy(false)}
  }
  if(code)return <div className="setup-form">
    <p className="pair-code" aria-label={'Pairing code '+code.split('').join(' ')}>{code}</p>
    <ol className="setup-steps"><li>Open FamilyTV on the TV or tablet.</li><li>Choose <strong>A child’s screen</strong>.</li><li>Enter this code. It works for 10 minutes.</li></ol>
    <p role="status">{screens>0?`${screens} ${screens===1?'screen':'screens'} linked`:'Waiting for the screen…'}</p>
    <button type="button" className="quiet" disabled={busy} onClick={()=>setCode('')}>Link a different screen</button>
  </div>
  return <form onSubmit={pair} className="setup-form">
    <label>Screen name<input maxLength={60} placeholder="Living room TV" value={name} onChange={e=>setName(e.target.value)}/></label>
    <label className="toggle"><input type="checkbox" checked={allowStart} disabled={!pin} onChange={e=>setAllowStart(e.target.checked)}/> Start videos here with your PIN</label>
    <button className="primary" disabled={busy}>Get pairing code</button>
  </form>
}

// First-run setup, one step on screen at a time. Every step can be skipped and finished later from the dashboard.
export default function SetupGuide({start,onClose,onExpired,onChanged}:{start?:number;onClose:()=>void;onExpired:()=>void;onChanged:()=>void}){
  const [setup,setSetup]=useState<Setup>()
  const [purpose,setPurpose]=useState<Purpose>('')
  const [children,setChildren]=useState<Child[]>([])
  const [step,setStep]=useState<number|undefined>(start)
  const [error,setError]=useState('')
  const [revision,setRevision]=useState(0)
  const fail=useCallback((e:unknown)=>{
    if(e instanceof ApiError&&e.status===401)onExpired()
    else setError(errorMessage(e))
  },[onExpired])
  const refresh=useCallback(()=>{setRevision(n=>n+1);onChanged()},[onChanged])
  useEffect(()=>{
    let live=true
    let timer:ReturnType<typeof setTimeout>
    async function load(){
      try{
        const [admin,list]=await Promise.all([request<{setup:Setup;purpose?:Purpose}>('admin'),request<{profiles:Child[]}>('profiles')])
        if(!live)return
        setSetup(admin.setup);setPurpose(admin.purpose||'');setChildren(list.profiles||[])
        setStep(current=>current??firstOpenStep(admin.setup))
      }catch(e){if(live)fail(e)}
      // A screen links from the TV itself, so look again while the last step waits.
      if(live)timer=setTimeout(load,4000)
    }
    void load()
    return ()=>{live=false;clearTimeout(timer)}
  },[revision,fail])
  useEffect(()=>{document.getElementById('setup-title')?.focus()},[step])
  if(!setup||step===undefined)return <section className="setup" aria-busy="true"><p role="status">{error||'Loading…'}</p></section>
  const total=setupSteps.length
  if(step>=total)return <section className="setup" aria-labelledby="setup-title">
    <h1 id="setup-title" tabIndex={-1}>{firstOpenStep(setup)>=total?'All set':'Setup paused'}</h1>
    <p>{firstOpenStep(setup)>=total?'Start a video from the TV with your PIN, or from a child’s profile here.':`${setupSteps.filter((_,i)=>!stepDone(setup,i)).length} steps left. Finish them any time from the dashboard.`}</p>
    <PhoneLink/>
    <button className="primary" onClick={onClose}>Open dashboard</button>
  </section>
  const done=stepDone(setup,step)
  const next=()=>{setError('');setStep(step+1)}
  return <section className="setup" aria-labelledby="setup-title" data-done={done}>
    <div className="setup-progress">
      <span>Step {step+1} of {total}</span>
      <ol aria-label="Setup steps">{setupSteps.map((label,i)=><li key={label} aria-current={i===step?'step':undefined} className={(stepDone(setup,i)?'done ':'')+(i===step?'current':'')}>
        <span className="visually-hidden">{label}{stepDone(setup,i)?' (done)':''}</span>
      </li>)}</ol>
    </div>
    <h1 id="setup-title" tabIndex={-1}>{setupSteps[step]}</h1>
    <p className="setup-lede">{[
      'FamilyTV shows only what fits. You can change this later in the dashboard.',
      'Each child gets their own videos and limits.',
      'Show FamilyTV the folder or drive with your videos. Children see none of them until you approve.',
      'Tick the videos this child may watch.',
      'You type it on a TV to start a video. Keep it from the children.',
      'Pair the screen your child watches on.',
    ][step]}</p>
    {step===0&&<PurposeChoice value={purpose} saved={p=>{setPurpose(p);refresh()}} onError={fail}/>}
    {step===1&&<ChildStep children={children} added={refresh} onError={fail}/>}
    {step===2&&<div className="setup-form"><Scanner refresh={refresh} compact/></div>}
    {step===3&&<ApproveStep children={children} changed={refresh} onError={fail}/>}
    {step===4&&(setup.pin?<p className="setup-count">PIN saved</p>:<PinStep saved={refresh} onError={fail}/>)}
    {step===5&&<ScreenStep pin={setup.pin} screens={setup.screens} onError={fail}/>}
    {error&&<p role="alert">{error}</p>}
    <div className="setup-nav">
      {step>0&&<button type="button" className="quiet" onClick={()=>{setError('');setStep(step-1)}}>Back</button>}
      <button type="button" className="next" onClick={next}>{done?(step===total-1?'Finish':'Next'):'Skip'}</button>
      <button type="button" className="link" onClick={onClose}>Finish later</button>
    </div>
  </section>
}
