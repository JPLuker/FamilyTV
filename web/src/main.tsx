import Brand, {ToyTV} from './Brand'
import React,{useCallback,useEffect,useState} from 'react'
import {createRoot} from 'react-dom/client'
import Viewer from './Viewer'
import DevicePairing from './DevicePairing'
import Profiles from './Profiles'
import MediaLibrary from './MediaLibrary'
import FactLibrary from './FactLibrary'
import Lessons from './Lessons'
import GettingStarted from './GettingStarted'
import PhoneLink from './PhoneLink'
import ComputerApp from './ComputerApp'
import Onboarding from './Onboarding'
import {SetupChoices,useHousehold} from './Features'
import {ApiError,errorMessage,request} from './api'
import './style.css'
import './childViewer.css'

type Phase='loading'|'setup'|'login'|'dashboard'|'guide'|'choices'
function ParentPin({onExpired,onSaved}:{onExpired:()=>void;onSaved:()=>void}){
  const [pin,setPin]=useState('')
  const [busy,setBusy]=useState(false)
  const [message,setMessage]=useState('')
  async function save(event:React.FormEvent){
    event.preventDefault()
    setBusy(true);setMessage('')
    try{
      await request('admin/pin','PUT',{pin})
      setMessage(pin?'Parent PIN saved.':'Parent PIN removed.')
      onSaved()
      setPin('')
    }catch(error){
      if(error instanceof ApiError && error.status===401)onExpired()
      else setMessage(errorMessage(error))
    }finally{setBusy(false)}
  }
  return <details id="parent-pin-settings"><summary className="setting-row"><span className="row-icon" aria-hidden="true">🔒</span><span className="row-text"><strong>Parent PIN</strong><span>Starts videos on a TV and protects this dashboard</span></span></summary><form onSubmit={save}>
    <p>The PIN starts videos on a TV and is asked for along with your password when you sign in here. Saving signs out other parent browsers.</p>
    <label>New parent PIN (6–12 digits)<input type="password" inputMode="numeric" autoComplete="off" maxLength={12} pattern="[0-9]{6,12}" value={pin} onChange={e=>setPin(e.target.value)}/></label>
    <button disabled={busy}>{pin?'Save parent PIN':'Remove parent PIN'}</button>
    {message&&<p role="status">{message}</p>}
  </form></details>
}
function App() {
  const [incomingTV,setIncomingTV]=useState<string>()
  useEffect(()=>{
    function readPairing(){
      const challenge=location.hash.match(/^#pair-tv=([0-9a-f]{64})$/)?.[1]
      if(!challenge)return
      setIncomingTV(challenge)
      history.replaceState(null,'',location.pathname+location.search)
    }
    readPairing()
    window.addEventListener('hashchange',readPairing)
    return ()=>window.removeEventListener('hashchange',readPairing)
  },[])
  const [phase,setPhase]=useState<Phase>('loading')
  const [pin,setPin]=useState('')
  const [profileRevision,setProfileRevision]=useState(0)
  const [factRevision,setFactRevision]=useState(0)
  const [mediaRevision,setMediaRevision]=useState(0)
  const [setupRevision,setSetupRevision]=useState(0)
  const household=useHousehold(setupRevision,phase==='dashboard')
  const {purpose,features}=household
  const home=purpose==='home'
  const mediaChanged=useCallback(()=>setMediaRevision(n=>n+1),[])
  const [,setHasProfiles]=useState<boolean>()
  const [hasApproval,setHasApproval]=useState<boolean>()
  const [password,setPassword]=useState('')
  const [error,setError]=useState('')
  const [busy,setBusy]=useState(false)
  const [attempt,setAttempt]=useState(0)
  const [guideStep,setGuideStep]=useState<number>()

  const onExpired=useCallback(()=>{setPhase('login');setError('Sign in again to continue.')},[])
  useEffect(()=>{
    let active=true
    async function connect(){
      try {
        const {needs_setup}=await request<{needs_setup:boolean}>('setup/status')
        if (!needs_setup) await request('admin')
        if (active) setPhase(needs_setup?'setup':'dashboard')
      } catch(error) {
        if (!active) return
        if(error instanceof ApiError && error.status===401) setPhase('login')
        else setError('Cannot connect to Montessori.')
      }
    }
    void connect()
    return ()=>{active=false}
  },[attempt])
  async function submit(e:React.FormEvent){
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      await request('login','POST',{password,pin})
      setPassword('');setPin('')
      setSetupRevision(n=>n+1)
      setPhase('dashboard')
    } catch(error){setError(errorMessage(error))} finally {setBusy(false)}
  }
  async function logout(){
    setError('')
    try{await request('logout','POST');setPhase('login')}catch(error){setError(errorMessage(error))}
  }
  return <main className="parent">
    <header><Brand/>{(phase==='dashboard'||phase==='guide'||phase==='choices')&&<button className="quiet" onClick={logout}>Sign out</button>}</header>
    {phase==='loading' ? <>
      <p role="status">{error||'Connecting…'}</p>
      {error && <button onClick={()=>{setError('');setAttempt(n=>n+1)}}>Retry connection</button>}
    </> : phase==='setup'||phase==='guide'||phase==='choices' ? <Onboarding key="setup" mode={phase==='setup'?'new':phase} start={guideStep} onExpired={onExpired}
        onSignedIn={()=>{setSetupRevision(n=>n+1);setPhase('guide')}} onChanged={()=>setSetupRevision(n=>n+1)}
        onClose={()=>{setGuideStep(undefined);setSetupRevision(n=>n+1);setPhase('dashboard');window.scrollTo(0,0)}}/>
    : phase==='dashboard' ? <div className="dashboard">
      <div className="welcome-card"><h1 id="welcome">Dashboard</h1><ToyTV/></div>
      <nav className="jump" aria-label="Dashboard sections"><ul>
        <li><a href="#children">{home?'Children':purpose==='classroom'?'Classes':'Profiles'}</a></li>
        <li><a href="#videos">Videos</a></li>
        <li><a href="#screens">Screens</a></li>
        {features.facts&&<li><a href="#facts">Fun facts</a></li>}
        {!home&&features.lessons&&<li><a href="#lessons">Lessons</a></li>}
        <li><a href="#settings">Settings</a></li>
      </ul></nav>
      <GettingStarted purpose={purpose} revision={profileRevision+mediaRevision+setupRevision+(hasApproval?1:0)} open={step=>{setGuideStep(step);setPhase('guide')}}/>
      <PhoneLink/>
      <section className="panel" id="children" aria-label={home?'Children':'Profiles'}>
        <Profiles onExpired={onExpired} onProfiles={setHasProfiles} onChanged={()=>setProfileRevision(n=>n+1)} factRevision={factRevision} purpose={purpose} features={features}/>
      </section>
      <section className="panel" id="videos" aria-label="Videos">
        <MediaLibrary profileRevision={profileRevision} onApproval={setHasApproval} onMedia={mediaChanged} youtube={features.youtube}/>
      </section>
      <div className="panel" id="screens">
        <DevicePairing challenge={incomingTV} onPaired={()=>{setIncomingTV(undefined);setSetupRevision(n=>n+1)}} profileRevision={profileRevision}/>
      </div>
      {/* Anything turned off under Setup choices stays out of the way, and comes back when it's turned on. */}
      {features.facts&&<div className="panel" id="facts"><FactLibrary onExpired={onExpired} onChanged={()=>setFactRevision(n=>n+1)} home={home}/></div>}
      {!home&&features.lessons&&<div className="panel" id="lessons"><Lessons onExpired={onExpired} revision={profileRevision+factRevision+mediaRevision}/></div>}
      <section className="panel" id="settings" aria-labelledby="settings-heading">
        <h2 id="settings-heading">Settings</h2>
        <div className="settings-list">
          <ParentPin onExpired={onExpired} onSaved={()=>setSetupRevision(n=>n+1)}/>
          <SetupChoices household={household} change={()=>setPhase('choices')}/>
          <ComputerApp onExpired={onExpired}/>
        </div>
      </section>
      {error&&<p role="alert">{error}</p>}
    </div> : <section aria-labelledby="heading">
      <div className="welcome-card"><h1 id="heading">Parent sign in</h1><ToyTV/></div>
      <form onSubmit={submit}>
        <label htmlFor="password">Password</label>
        <input id="password" type="password" autoComplete="current-password" minLength={12} maxLength={256} required value={password} onChange={e=>setPassword(e.target.value)}/>
        <label htmlFor="parent-pin">Parent PIN, if you set one</label>
        <input id="parent-pin" type="password" inputMode="numeric" autoComplete="off" pattern="[0-9]{6,12}" maxLength={12} value={pin} onChange={e=>setPin(e.target.value)}/>
        {error&&<p role="alert">{error}</p>}
        <button className="primary" disabled={busy}>{busy?'Working…':'Sign in'}</button>
      </form>
    </section>}
  </main>
}
createRoot(document.getElementById('root')!).render(<React.StrictMode>{location.pathname==='/watch'?<Viewer/>:<App/>}</React.StrictMode>)

// The child's screen is its own app: its own manifest, its own service worker,
// installable on a tablet or TV browser. The server already swaps the manifest; this
// covers development servers.
if(location.pathname==='/watch'){
  document.querySelector<HTMLLinkElement>('link[rel=manifest]')?.setAttribute('href','/watch.webmanifest')
  document.querySelector('meta[name=theme-color]')?.setAttribute('content','#1d1640')
  if('serviceWorker' in navigator && window.isSecureContext)navigator.serviceWorker.register('/watch-sw.js',{scope:'/watch'}).catch(()=>{/* It still works as a web page. */})
}
if(location.pathname==='/' && 'serviceWorker' in navigator && window.isSecureContext){
  navigator.serviceWorker.register('/sw.js').catch(()=>{/* The dashboard also runs in a regular browser tab. */})
}
