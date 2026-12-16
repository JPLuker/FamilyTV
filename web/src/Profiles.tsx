import {useEffect, useRef, useState} from 'react'
import DiscoverySettings,{discoveryDefaults,type Discovery} from './DiscoverySettings'
import SessionControls from './SessionControls'
import {ApiError, errorMessage, request} from './api'

import {grades} from './FactLibrary'
import ProfileTime,{type Policy} from './ProfileTime'
import {avatars} from './avatars'
import GameSettings,{type ArcadeSettings} from './GameSettings'
import {allFeatures,type Features} from './Features'
import type {Purpose} from './Purpose'

type Settings = {
 kind?:string
 members?:string[]
 mix?:string
 grade?:string
 subjects?:string
 ending_topic?:string
 viewing_policy?:Policy
 resume_videos?:boolean
 quiet_ending:boolean
  blocked_series?:string; blocked_creators?:string; blocked_categories?:string
  avatar?:string
  max_video_minutes?:number
  discovery:Discovery
  name: string
  navigation: string
  captions: boolean
  audio_description: boolean
  large_text:boolean
  high_contrast:boolean
  ending_music:boolean
  reduced_motion: boolean
 arcade?:ArcadeSettings
}
type Profile = Settings & {id: string}
const defaults: Settings = {quiet_ending:false,discovery:discoveryDefaults,name:'', navigation:'visual', captions:false, audio_description:false, reduced_motion:false,large_text:false,high_contrast:false,ending_music:false}
const navigationModes: Record<string,string> = {visual:'Pictures', 'visual-text':'Pictures and text', text:'Text'}
const toggles = [['resume_videos','Resume a video from its saved position'], ['captions','Captions'], ['audio_description','Audio description'], ['reduced_motion','Reduced motion'], ['large_text','Larger text'], ['high_contrast','High contrast'], ['ending_music','Session-ending music'], ['quiet_ending','Quiet ending (message only)']] as const

export default function Profiles({onExpired,onProfiles,onChanged,factRevision,purpose='',features=allFeatures}: {onExpired: () => void;onProfiles:(present:boolean)=>void;onChanged:()=>void;factRevision:number;purpose?:Purpose;features?:Features}) {
  const [topics,setTopics] = useState<string[]>([])
  const [formOpen,setFormOpen] = useState(false)
  useEffect(()=>{
    let active=true
    request<{subjects:string[]}>('facts').then(result=>{if(active)setTopics(result.subjects)}).catch(()=>{/* The topic list falls back to Any topic. */})
    return ()=>{active=false}
  },[factRevision])
  const [profiles,setProfiles] = useState<Profile[]>([])
  const [loading,setLoading] = useState(true)
  const [error,setError] = useState('')
  const [notice,setNotice] = useState('')
  const [busy,setBusy] = useState(false)
  const [reload,setReload] = useState(0)
  const [sessionProfile,setSessionProfile]=useState<Profile>()
  const [editing,setEditing] = useState<string>()
  const [settings,setSettings] = useState<Settings>(defaults)
  const nameInput = useRef<HTMLInputElement>(null)

  useEffect(() => {
    let active = true
    setLoading(true)
    setError('')
    request<{profiles:Profile[]}>('profiles').then(result => {
      if (active) setProfiles(result.profiles)
    }).catch(error => {
      if (!active) return
      if (error instanceof ApiError && error.status === 401) onExpired()
      else setError(errorMessage(error))
    }).finally(() => {if (active) setLoading(false)})
    return () => {active = false}
  }, [reload,onExpired])

  useEffect(()=>{
    if(!loading && !error)onProfiles(profiles.length>0)
  },[loading,error,profiles,onProfiles])
  function reset() {
    setFormOpen(false)
    setEditing(undefined)
    setSettings(defaults)
  }
  function edit({id,...values}:Profile) {
    setFormOpen(true)
    setEditing(id)
    setSettings({...values,discovery:{...discoveryDefaults,...values.discovery}})
    setNotice('')
    nameInput.current?.focus()
  }
  async function mutate(operation:() => Promise<void>) {
    setBusy(true)
    setError('')
    setNotice('')
    try {await operation()} catch(error) {
      if(error instanceof ApiError && error.status===401) onExpired()
      else setError(errorMessage(error))
    } finally {setBusy(false)}
  }
  function save(event:React.FormEvent) {
    event.preventDefault()
    void mutate(async () => {
      const body={...settings,kind}
      if(body.kind!=='together'){delete body.members;delete body.mix}
      const p = await request<Profile>(editing ? 'profiles/'+encodeURIComponent(editing) : 'profiles', editing ? 'PUT' : 'POST', body)
      setProfiles(previous => editing ? previous.map(old => old.id===editing ? p : old) : [...previous,p])
      reset()
      onChanged();setNotice('Saved '+p.name+'.')
    })
  }
  function remove(p:Profile) {
    if (!window.confirm('Remove '+p.name+' and their profile settings?')) return
    void mutate(async () => {
      await request('profiles/'+encodeURIComponent(p.id),'DELETE')
      setProfiles(previous => previous.filter(old => old.id!==p.id))
      if (editing===p.id) reset()
      if(sessionProfile?.id===p.id)setSessionProfile(undefined)
      onChanged();setNotice('Removed '+p.name+'.')
    })
  }
  const classroom=purpose==='classroom'
  // Home sets up children, a classroom sets up classes. Before the choice is made, every type shows.
  const kinds:[string,string][]=[]
  if(purpose!=='classroom')kinds.push(['','Child'])
  if(purpose!=='home')kinds.push(['classroom','Class'])
  if(purpose!=='classroom'&&features.together)kinds.push(['together','Watch together'])
  // Editing keeps the profile's own type, even one that this setup no longer offers.
  const current=settings.kind||''
  if(editing&&!kinds.some(([k])=>k===current))kinds.push([current,current==='classroom'?'Class':current==='together'?'Watch together':'Child'])
  const kind=kinds.some(([k])=>k===current)?current:kinds[0][0]
  const heading=purpose==='home'?'Children':classroom?'Classes':'Child profiles'
  const games=features.games&&features.facts
  return <>
    <h2>{heading}</h2>
    {loading && <p role="status">Loading profiles…</p>}
    {error && <p role="alert">{error} <button onClick={() => setReload(n => n+1)}>Reload profiles</button></p>}
    {!error && !loading && !profiles.length && <p>{classroom?'Add a class to choose what it can watch.':'Add a profile to choose a child’s viewing preferences.'}</p>}
    <ul aria-label={heading} className="profile-list">{profiles.map(p => <li key={p.id}>
      <strong><span aria-hidden="true">{avatars[p.avatar||'']}</span> {p.name}</strong> · {[p.kind==='classroom'&&!classroom?'Class':'',p.kind==='together'?'Watch together: '+(p.members||[]).map(id=>profiles.find(c=>c.id===id)?.name).filter(Boolean).join(' and '):'',p.grade?(p.grade==='K'?'Kindergarten':'Grade '+p.grade):'',navigationModes[p.navigation],...toggles.filter(([key])=>p[key]).map(([,label])=>label),p.arcade?.enabled&&games?'Games':''].filter(Boolean).join(' · ')}
      <div className="actions">
        <button className="quiet" disabled={busy} aria-label={'Viewing session for '+p.name} onClick={()=>setSessionProfile(p)}>Session</button>
        <button className="quiet" disabled={busy} onClick={() => edit(p)} aria-label={'Edit '+p.name}>Edit</button>
        <button className="quiet" disabled={busy} onClick={() => remove(p)} aria-label={'Remove '+p.name}>Remove</button>
      </div>
    </li>)}</ul>
    {sessionProfile&&<SessionControls key={"session-"+sessionProfile.id} profile={sessionProfile} close={()=>setSessionProfile(undefined)}/>}
    <details className="form-panel" open={formOpen||(!loading&&!error&&!profiles.length)||Boolean(editing)} onToggle={e=>setFormOpen(e.currentTarget.open)}>
    <summary>{editing ? (kind==='classroom'?'Edit class':'Edit profile') : classroom?'Add a class':purpose==='home'?'Add a child':'Add a profile'}</summary>
    <form onSubmit={save}>
      <label htmlFor="child-name">{kind==='classroom'?'Class name':'Profile name'}</label>
      <input ref={nameInput} id="child-name" value={settings.name} maxLength={50} required onChange={e => setSettings({...settings,name:e.target.value})}/>
      {kinds.length>1&&<label>Profile type<select value={kind} onChange={e=>setSettings({...settings,kind:e.target.value})}>
        {kinds.map(([value,label])=><option key={value} value={value}>{label}</option>)}
      </select></label>}
      {kind==='together'&&<fieldset><legend>Who watches together</legend>
        {profiles.filter(c=>!c.kind&&c.id!==editing).map(c=><label className="toggle" key={c.id}><input type="checkbox" checked={settings.members?.includes(c.id)||false} onChange={e=>setSettings({...settings,members:e.target.checked?[...(settings.members||[]),c.id]:(settings.members||[]).filter(id=>id!==c.id)})}/> {c.name}</label>)}
        {profiles.filter(c=>!c.kind&&c.id!==editing).length<2&&<p>Add at least two family profiles first.</p>}
        <label>Videos to show<select value={settings.mix||''} onChange={e=>setSettings({...settings,mix:e.target.value})}>
          <option value="">Only videos approved for every child here</option><option value="any">Videos approved for any child here</option>
        </select></label>
        <p>This profile uses each child's approvals. You don't approve videos for it directly.</p>
      </fieldset>}
      <label>Grade<select value={settings.grade||''} onChange={e=>setSettings({...settings,grade:e.target.value})}>
        <option value="">Any grade</option>{grades.map(g=><option key={g} value={g}>{g==='K'?'Kindergarten':'Grade '+g}</option>)}
      </select></label>
      {kind==='classroom'&&<label>Classroom subjects (one per line; leave empty for all)<textarea rows={3} maxLength={512} value={settings.subjects||''} onChange={e=>setSettings({...settings,subjects:e.target.value})}/></label>}
      <label>Profile avatar<select value={settings.avatar||''} onChange={e=>setSettings({...settings,avatar:e.target.value})}>
        <option value="">None</option>{Object.entries(avatars).map(([name,symbol])=><option value={name} key={name}>{symbol} {name}</option>)}
      </select></label>
      <label>Maximum video length in minutes (0 for no limit)<input type="number" min="0" max="1440" required value={settings.max_video_minutes||0} onChange={e=>setSettings({...settings,max_video_minutes:Number(e.target.value)})}/></label>
      <label htmlFor="navigation">Navigation</label>
      <select id="navigation" value={settings.navigation} onChange={e => setSettings({...settings,navigation:e.target.value})}>
        {Object.entries(navigationModes).map(([value,label]) => <option key={value} value={value}>{label}</option>)}
      </select>
      <details><summary>Content restrictions</summary><p>Enter one exact library name per line. These restrictions also apply to individually approved videos.</p>
        {([['blocked_series','Blocked series'],['blocked_creators','Blocked creators'],['blocked_categories','Blocked custom categories']] as const).map(([key,label])=><label key={key}>{label}<textarea rows={3} maxLength={2048} value={settings[key]||''} onChange={e=>setSettings({...settings,[key]:e.target.value})}/></label>)}
      </details>
      <ProfileTime key={editing||"new"} value={settings.viewing_policy||{}} change={viewing_policy=>setSettings({...settings,viewing_policy})}/>
      {features.facts&&<label>Ending fact topic<select value={settings.ending_topic||''} onChange={e=>setSettings({...settings,ending_topic:e.target.value})}><option value="">Any topic</option>{[...new Set([...topics,...(settings.ending_topic?[settings.ending_topic]:[])])].map(topic=><option key={topic}>{topic}</option>)}</select></label>}
      {games&&<GameSettings value={settings.arcade||{}} classroom={kind==='classroom'} change={arcade=>setSettings({...settings,arcade})}/>}
      <DiscoverySettings value={settings.discovery} change={discovery=>setSettings({...settings,discovery})}/>
      {toggles.map(([key,label]) => <label className="toggle" key={key}><input type="checkbox" checked={settings[key]} onChange={e=>setSettings({...settings,[key]:e.target.checked})}/> {label}</label>)}
      <button className="primary" disabled={busy||loading}>{editing ? 'Save changes' : kind==='classroom'?'Add class':'Add profile'}</button>
      {editing && <button type="button" className="quiet" onClick={reset} disabled={busy}>Cancel</button>}
    </form>
    </details>
    <p role="status">{notice}</p>
    <a href="/api/profiles/export" download>Export profile settings</a>
  </>
}
