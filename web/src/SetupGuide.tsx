import {useCallback,useEffect,useState} from 'react'
import {ApiError,errorMessage,request} from './api'
import {avatars} from './avatars'
import {Scanner} from './CatalogTools'
import {grades} from './FactLibrary'
import {allFeatures,FeatureChoice,type Features} from './Features'
import type {ReviewedMedia} from './MediaReview'
import PhoneLink from './PhoneLink'
import {PurposeChoice,type Purpose} from './Purpose'

export type Setup={purpose:boolean;features:boolean;profiles:boolean;videos:boolean;approved:boolean;pin:boolean;screens:number}
type Child={id:string;name:string;kind?:string;avatar?:string}

// Setup in the order a parent thinks about it. A classroom sets up classes instead of children.
export function setupSteps(purpose:Purpose){
  const classroom=purpose==='classroom'
  return ['Where will you use FamilyTV?','Create your parent account','Choose what FamilyTV does','Find your videos',
    classroom?'Add a class':'Add a child',classroom?'Choose what the class can watch':'Choose what they can watch',
    'Set a parent PIN',classroom?'Link the classroom screen':'Link a TV or tablet']
}
export const stepCount=8
// The parent account step is always done: nobody reaches the guide without one.
export function stepDone(setup:Setup,index:number){
  return [setup.purpose,true,setup.features,setup.videos,setup.profiles,setup.approved,setup.pin,setup.screens>0][index]
}
export function firstOpenStep(setup:Setup){
  for(let i=0;i<stepCount;i++)if(!stepDone(setup,i))return i
  return stepCount
}
export function ledes(purpose:Purpose){
  const classroom=purpose==='classroom'
  return [
    'FamilyTV shows only what fits. You can change this later under Setup choices.',
    classroom?'Only you sign in here. You’ll add your class after this.':'Only grown-ups sign in here. You’ll add your children after this.',
    'Tick what you’d like. Anything you leave off stays hidden. You can change this later under Setup choices.',
    classroom?'Show FamilyTV the folder or drive with your videos. Students see none of them until you approve.':'Show FamilyTV the folder or drive with your videos. Children see none of them until you approve.',
    classroom?'One profile for the whole class. Students don’t need their own.':'Each child gets their own videos and limits.',
    classroom?'Tick the videos this class may watch.':'Tick the videos this child may watch.',
    classroom?'You type it on the classroom screen to start a video. Keep it from students.':'You type it on a TV to start a video. Keep it from the children.',
    classroom?'Pair the screen your class watches.':'Pair the screen your child watches on.',
  ]
}

// The step dots, shared with the two steps that come before the parent account exists.
export function SetupProgress({step,purpose,done}:{step:number;purpose:Purpose;done:(i:number)=>boolean}){
  const labels=setupSteps(purpose)
  return <div className="setup-progress">
    <span>Step {step+1} of {stepCount}</span>
    <ol aria-label="Setup steps">{labels.map((label,i)=><li key={label} aria-current={i===step?'step':undefined} className={(done(i)?'done ':'')+(i===step?'current':'')}>
      <span className="visually-hidden">{label}{done(i)?' (done)':''}</span>
    </li>)}</ol>
  </div>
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

// A classroom adds a class, not each student. Grade picks facts and games that fit.
function ClassStep({children,added,onError}:{children:Child[];added:()=>void;onError:(e:unknown)=>void}){
  const [name,setName]=useState('')
  const [grade,setGrade]=useState('')
  const [busy,setBusy]=useState(false)
  async function save(e:React.FormEvent){
    e.preventDefault();setBusy(true)
    try{await request('profiles','POST',{name:name.trim(),kind:'classroom',grade,navigation:'visual-text'});setName('');added()}
    catch(error){onError(error)}finally{setBusy(false)}
  }
  const classes=children.filter(c=>c.kind==='classroom')
  return <form onSubmit={save} className="setup-form">
    {classes.length>0&&<ul className="setup-chips" aria-label="Classes added">{classes.map(c=><li key={c.id}>{c.name}</li>)}</ul>}
    <label>Class name<input id="setup-class-name" required maxLength={50} placeholder="Room 12" value={name} autoComplete="off" onChange={e=>setName(e.target.value)}/></label>
    <label>Grade<select value={grade} onChange={e=>setGrade(e.target.value)}>
      <option value="">Mixed or any grade</option>{grades.map(g=><option key={g} value={g}>{g==='K'?'Kindergarten':'Grade '+g}</option>)}
    </select></label>
    <button className="primary" disabled={busy||!name.trim()}>{classes.length?'Add another class':'Add class'}</button>
  </form>
}

// One child at a time, so a parent never approves a video for the wrong child by accident.
function ApproveStep({children,classroom,changed,onError}:{children:Child[];classroom:boolean;changed:()=>void;onError:(e:unknown)=>void}){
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
  if(!family.length)return <p>{classroom?'Add a class first.':'Add a child first.'}</p>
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
    {family.length>1&&<fieldset className="segmented"><legend>{classroom?'Class':'Child'}</legend>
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

function ScreenStep({pin,screens,classroom,onError}:{pin:boolean;screens:number;classroom:boolean;onError:(e:unknown)=>void}){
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
    <ol className="setup-steps"><li>Open FamilyTV on {classroom?'the classroom screen':'the TV or tablet'}.</li><li>Choose <strong>A child’s screen</strong>{classroom?'. That’s the choice for a screen students watch':''}.</li><li>Enter this code. It works for 10 minutes.</li></ol>
    <p role="status">{screens>0?`${screens} ${screens===1?'screen':'screens'} linked`:'Waiting for the screen…'}</p>
    <button type="button" className="quiet" disabled={busy} onClick={()=>setCode('')}>Link a different screen</button>
  </div>
  return <form onSubmit={pair} className="setup-form">
    <label>Screen name<input maxLength={60} placeholder={classroom?'Classroom TV':'Living room TV'} value={name} onChange={e=>setName(e.target.value)}/></label>
    <label className="toggle"><input type="checkbox" checked={allowStart} disabled={!pin} onChange={e=>setAllowStart(e.target.checked)}/> Start videos here with your PIN</label>
    <button className="primary" disabled={busy}>Get pairing code</button>
  </form>
}

// Setup after the parent account exists, one step on screen at a time. Every step can be skipped and finished later from the dashboard.
export default function SetupGuide({start,onClose,onExpired,onChanged}:{start?:number;onClose:()=>void;onExpired:()=>void;onChanged:()=>void}){
  const [setup,setSetup]=useState<Setup>()
  const [purpose,setPurpose]=useState<Purpose>('')
  const [features,setFeatures]=useState<Features>(allFeatures)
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
        const [admin,list]=await Promise.all([request<{setup:Setup;purpose?:Purpose;features?:Features}>('admin'),request<{profiles:Child[]}>('profiles')])
        if(!live)return
        setSetup(admin.setup);setPurpose(admin.purpose||'');setChildren(list.profiles||[])
        // Keep the same object while nothing changed, so a half-ticked features step isn't reset.
        const next={...allFeatures,...admin.features}
        setFeatures(old=>JSON.stringify(old)===JSON.stringify(next)?old:next)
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
  const labels=setupSteps(purpose)
  const classroom=purpose==='classroom'
  const left=labels.filter((_,i)=>!stepDone(setup,i)).length
  if(step>=stepCount)return <section className="setup" aria-labelledby="setup-title">
    <h1 id="setup-title" tabIndex={-1}>{left===0?'All set':'Setup paused'}</h1>
    <p>{left===0?(classroom?'Start a video from the classroom screen with your PIN, or from the class here.':'Start a video from the TV with your PIN, or from a child’s profile here.'):`${left} ${left===1?'step':'steps'} left. Finish them any time from the dashboard.`}</p>
    <PhoneLink/>
    <button className="primary" onClick={onClose}>Open dashboard</button>
  </section>
  const done=stepDone(setup,step)
  const next=()=>{setError('');setStep(step+1)}
  return <section className="setup" aria-labelledby="setup-title" data-done={done}>
    <SetupProgress step={step} purpose={purpose} done={i=>stepDone(setup,i)}/>
    <h1 id="setup-title" tabIndex={-1}>{labels[step]}</h1>
    <p className="setup-lede">{ledes(purpose)[step]}</p>
    {step===0&&<PurposeChoice value={purpose} saved={p=>{setPurpose(p);refresh()}} onError={fail}/>}
    {step===1&&<p className="setup-count">Your parent account is ready</p>}
    {step===2&&<FeatureChoice purpose={purpose} value={features} chosen={setup.features} button="Save and continue" saved={()=>{refresh();next()}} onError={fail}/>}
    {step===3&&<div className="setup-form"><Scanner refresh={refresh} compact/></div>}
    {step===4&&(classroom?<ClassStep children={children} added={refresh} onError={fail}/>:<ChildStep children={children} added={refresh} onError={fail}/>)}
    {step===5&&<ApproveStep children={children} classroom={classroom} changed={refresh} onError={fail}/>}
    {step===6&&(setup.pin?<p className="setup-count">PIN saved</p>:<PinStep saved={refresh} onError={fail}/>)}
    {step===7&&<ScreenStep pin={setup.pin} screens={setup.screens} classroom={classroom} onError={fail}/>}
    {error&&<p role="alert">{error}</p>}
    <div className="setup-nav">
      {step>0&&<button type="button" className="quiet" onClick={()=>{setError('');setStep(step-1)}}>Back</button>}
      <button type="button" className="next" onClick={next}>{done?(step===stepCount-1?'Finish':'Next'):'Skip'}</button>
      <button type="button" className="link" onClick={onClose}>Finish later</button>
    </div>
  </section>
}
