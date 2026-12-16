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
import SetupGuide,{ledes,SetupProgress,setupSteps} from './SetupGuide'
import {PurposeChoice,type Purpose} from './Purpose'
import {SetupChoices,useHousehold} from './Features'
import {ApiError,errorMessage,request} from './api'
import './style.css'
import './childViewer.css'

type Phase='loading'|'setup'|'login'|'dashboard'|'guide'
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
  return <details id="parent-pin-settings"><summary>Parent sign-in settings</summary><form onSubmit={save}>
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
  // The first two setup steps come before the parent account exists: where FamilyTV is used, then the account.
  const [firstPurpose,setFirstPurpose]=useState<Purpose>('')
  const [firstStep,setFirstStep]=useState(0)
  useEffect(()=>{if(phase==='setup')document.getElementById('setup-title')?.focus()},[phase,firstStep])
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
        else setError('Cannot connect to FamilyTV.')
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
      const fresh=phase==='setup'
      if(fresh)await request('setup','POST',{password})
      await request('login','POST',{password,pin:fresh?'':pin})
      setPassword('');setPin('')
      // A new account goes on to the setup guide at the next step. If saving the answer to the first step fails, the guide asks it again.
      if(fresh&&firstPurpose)await request('admin/purpose','PUT',{purpose:firstPurpose}).catch(()=>{})
      setGuideStep(fresh?2:undefined)
      setSetupRevision(n=>n+1)
      setPhase(fresh?'guide':'dashboard')
    } catch(error){setError(errorMessage(error))} finally {setBusy(false)}
  }
  async function logout(){
    setError('')
    try{await request('logout','POST');setPhase('login')}catch(error){setError(errorMessage(error))}
  }
  return <main className="parent">
    <header><Brand/>{(phase==='dashboard'||phase==='guide')&&<button className="quiet" onClick={logout}>Sign out</button>}</header>
    {phase==='loading' ? <>
      <p role="status">{error||'Connecting…'}</p>
      {error && <button onClick={()=>{setError('');setAttempt(n=>n+1)}}>Retry connection</button>}
    </> : phase==='guide' ? <SetupGuide start={guideStep} onExpired={onExpired} onChanged={()=>setSetupRevision(n=>n+1)} onClose={()=>{setGuideStep(undefined);setPhase('dashboard')}}/>
    : phase==='dashboard' ? <section aria-labelledby="welcome">
      <div className="welcome-card"><h1 id="welcome">Dashboard</h1><ToyTV/></div>
      <GettingStarted purpose={purpose} revision={profileRevision+mediaRevision+setupRevision+(hasApproval?1:0)} open={step=>{setGuideStep(step);setPhase('guide')}}/>
      <PhoneLink/>
      <DevicePairing challenge={incomingTV} onPaired={()=>{setIncomingTV(undefined);setSetupRevision(n=>n+1)}} profileRevision={profileRevision}/> 
      <Profiles onExpired={onExpired} onProfiles={setHasProfiles} onChanged={()=>setProfileRevision(n=>n+1)} factRevision={factRevision} purpose={purpose} features={features}/>
      <MediaLibrary profileRevision={profileRevision} onApproval={setHasApproval} onMedia={mediaChanged} youtube={features.youtube}/>
      {/* Anything turned off under Setup choices stays out of the way, and comes back when it's turned on. */}
      {features.facts&&<FactLibrary onExpired={onExpired} onChanged={()=>setFactRevision(n=>n+1)} home={home}/>}
      {!home&&features.lessons&&<Lessons onExpired={onExpired} revision={profileRevision+factRevision+mediaRevision}/>}
      <ParentPin onExpired={onExpired} onSaved={()=>setSetupRevision(n=>n+1)}/>
      <SetupChoices household={household} onExpired={onExpired} onSaved={()=>setSetupRevision(n=>n+1)}/>
      <ComputerApp onExpired={onExpired}/>
      {error&&<p role="alert">{error}</p>}
    </section> : phase==='setup'&&firstStep===0 ? <section className="setup" aria-labelledby="setup-title">
      <SetupProgress step={0} purpose={firstPurpose} done={i=>i===0&&Boolean(firstPurpose)}/>
      <h1 id="setup-title" tabIndex={-1}>{setupSteps(firstPurpose)[0]}</h1>
      <p className="setup-lede">{ledes(firstPurpose)[0]}</p>
      <PurposeChoice local value={firstPurpose} saved={setFirstPurpose} onError={()=>{}}/>
      <div className="setup-nav">
        <button type="button" className="next" disabled={!firstPurpose} onClick={()=>setFirstStep(1)}>Next</button>
      </div>
    </section> : phase==='setup' ? <section className="setup" aria-labelledby="setup-title">
      <SetupProgress step={1} purpose={firstPurpose} done={i=>i===0}/>
      <h1 id="setup-title" tabIndex={-1}>{setupSteps(firstPurpose)[1]}</h1>
      <p className="setup-lede">{ledes(firstPurpose)[1]}</p>
      <form onSubmit={submit} className="setup-form">
        <label htmlFor="password">Choose a password</label>
        <input id="password" type="password" aria-describedby="password-hint" autoComplete="new-password" minLength={12} maxLength={256} required value={password} onChange={e=>setPassword(e.target.value)}/>
        <p id="password-hint" className="hint">At least 12 characters. A short sentence is easy to remember.</p>
        {error&&<p role="alert">{error}</p>}
        <button className="primary" disabled={busy}>{busy?'Working…':'Create account'}</button>
      </form>
      <div className="setup-nav">
        <button type="button" className="quiet" onClick={()=>{setError('');setFirstStep(0)}}>Back</button>
      </div>
    </section> : <section aria-labelledby="heading">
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

if(location.pathname==='/' && 'serviceWorker' in navigator && window.isSecureContext){
  navigator.serviceWorker.register('/sw.js').catch(()=>{/* The dashboard also runs in a regular browser tab. */})
}
