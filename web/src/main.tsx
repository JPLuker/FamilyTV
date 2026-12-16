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
import SetupGuide from './SetupGuide'
import {PurposeSetting,usePurpose} from './Purpose'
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
  const purpose=usePurpose(setupRevision,phase==='dashboard')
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
      setGuideStep(undefined)
      // A new account goes straight into the setup guide. Returning parents land on the dashboard.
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
      <GettingStarted revision={profileRevision+mediaRevision+setupRevision+(hasApproval?1:0)} open={step=>{setGuideStep(step);setPhase('guide')}}/>
      <PhoneLink/>
      <DevicePairing challenge={incomingTV} onPaired={()=>{setIncomingTV(undefined);setSetupRevision(n=>n+1)}} profileRevision={profileRevision}/> 
      <Profiles onExpired={onExpired} onProfiles={setHasProfiles} onChanged={()=>setProfileRevision(n=>n+1)} factRevision={factRevision} home={home}/>
      <MediaLibrary profileRevision={profileRevision} onApproval={setHasApproval} onMedia={mediaChanged}/>
      <FactLibrary onExpired={onExpired} onChanged={()=>setFactRevision(n=>n+1)} home={home}/>
      {/* At home the classroom tools stay out of the way. They come back if the parent changes Where you use FamilyTV. */}
      {!home&&<Lessons onExpired={onExpired} revision={profileRevision+factRevision+mediaRevision}/>}
      <ParentPin onExpired={onExpired} onSaved={()=>setSetupRevision(n=>n+1)}/>
      <PurposeSetting purpose={purpose} onExpired={onExpired} onSaved={()=>setSetupRevision(n=>n+1)}/>
      <ComputerApp onExpired={onExpired}/>
      {error&&<p role="alert">{error}</p>}
    </section> : <section aria-labelledby="heading">
      <div className="welcome-card"><h1 id="heading">{phase==='setup'?'Create parent account':'Parent sign in'}</h1><ToyTV/></div>
      {phase==='setup'&&<p>Only parents sign in here. You’ll add your children next.</p>}
      <form onSubmit={submit}>
        <label htmlFor="password">Password</label>
        <input id="password" type="password" aria-describedby={phase==='setup'?'password-hint':undefined} autoComplete={phase==='setup'?'new-password':'current-password'} minLength={12} maxLength={256} required value={password} onChange={e=>setPassword(e.target.value)}/>
        {phase==='setup'&&<p id="password-hint" className="hint">At least 12 characters</p>}
        {phase==='login'&&<><label htmlFor="parent-pin">Parent PIN, if you set one</label>
        <input id="parent-pin" type="password" inputMode="numeric" autoComplete="off" pattern="[0-9]{6,12}" maxLength={12} value={pin} onChange={e=>setPin(e.target.value)}/></>}
        {error&&<p role="alert">{error}</p>}
        <button className="primary" disabled={busy}>{busy?'Working…':phase==='setup'?'Create account':'Sign in'}</button>
      </form>
    </section>}
  </main>
}
createRoot(document.getElementById('root')!).render(<React.StrictMode>{location.pathname==='/watch'?<Viewer/>:<App/>}</React.StrictMode>)

if(location.pathname==='/' && 'serviceWorker' in navigator && window.isSecureContext){
  navigator.serviceWorker.register('/sw.js').catch(()=>{/* The dashboard also runs in a regular browser tab. */})
}
