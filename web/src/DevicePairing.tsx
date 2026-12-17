import {useEffect,useState} from 'react'
import {errorMessage,request} from './api'

export default function DevicePairing({challenge,onPaired,profileRevision}:{
  challenge?:string;onPaired:()=>void;profileRevision:number
}){
  const path='devices'
  const [screens,setScreens]=useState<{id:string;name?:string;profile:string;allow_start:boolean}[]>([])
  const [profiles,setProfiles]=useState<{id:string;name:string}[]>([])
  useEffect(()=>{
    let live=true
    request<{profiles:{id:string;name:string}[]}>('profiles').then(r=>{if(live)setProfiles(r.profiles||[])}).catch(e=>{if(live)setNotice(errorMessage(e))})
    return ()=>{live=false}
  },[profileRevision])
  const [name,setName]=useState('')
  const [editing,setEditing]=useState('')
  const [draft,setDraft]=useState('')
  const [allowStart,setAllowStart]=useState(false)
  const [code,setCode]=useState('')
  const [notice,setNotice]=useState('')
  const [busy,setBusy]=useState(false)
  const [linkOpen,setLinkOpen]=useState(false)
  const [loaded,setLoaded]=useState(false)
  // On the computer app the dashboard is often open at localhost, which a TV
  // or another device can't reach, so links use the home Wi-Fi address.
  const [homeAddress,setHomeAddress]=useState('')
  useEffect(()=>{
    let live=true
    request<{computer?:{phone_address?:string}|null}>('admin').then(r=>{if(live)setHomeAddress(r.computer?.phone_address||'')}).catch(()=>{/* Fall back to this page's address. */})
    return ()=>{live=false}
  },[])
  const linkBase=homeAddress||location.origin
  useEffect(()=>{
    let mounted=true
    async function refresh(){
      try{const value=await request<{devices:typeof screens}>(path);if(mounted){setScreens(value.devices);setLoaded(true)}}
      catch(e){if(mounted)setNotice(errorMessage(e))}
    }
    void refresh()
    const timer=setInterval(refresh,5000)
    return()=>{mounted=false;clearInterval(timer)}
  },[path])
  async function change(method:'POST'|'PUT'|'DELETE'){
    if(method==='DELETE'&&!window.confirm('Disconnect every device from this household?'))return
    setBusy(true);setNotice('')
    try{
      const result=await request<{code?:string}>(path,method,method==='DELETE'?undefined:{name,challenge:method==='PUT'?challenge:undefined,allow_start:allowStart})
      setCode(result.code||'');setName('')
      if(method==='DELETE'){setScreens([]);setNotice('Devices disconnected.')}
      if(method==='PUT'){onPaired();setNotice('TV authorized. Choose Open paired viewer on the TV.')}
    }catch(e){setNotice(errorMessage(e))}finally{setBusy(false)}
  }
  return <section id="household-devices" aria-label="Household devices"><h2>Screens</h2>
    {challenge&&<button className="primary" disabled={busy} onClick={()=>change('PUT')}>Pair TV {challenge.slice(0,8)}</button>}
    <details className="form-panel" open={linkOpen||(loaded&&!screens.length)||Boolean(code)||Boolean(challenge)} onToggle={e=>setLinkOpen(e.currentTarget.open)}><summary>Link a screen</summary>
    <label>New screen name (optional)<input value={name} maxLength={60} placeholder="Living room TV" onChange={e=>setName(e.target.value)}/></label>
    <label className="toggle"><input type="checkbox" checked={allowStart} onChange={e=>setAllowStart(e.target.checked)}/> Start videos here with the parent PIN</label>
    <button className={challenge?'quiet':'primary'} disabled={busy} onClick={()=>change('POST')}>{code?'Replace pairing code':'Get pairing code'}</button>
    {code&&<><p>Pairing code <strong>{code}</strong> · works for 10 minutes. Type it in the Montessori app on the TV.</p>
      <label>Or open this link in the browser on the child’s screen<input readOnly value={linkBase+'/watch#'+code} onFocus={e=>e.target.select()}/></label>
      <p className="hint">It works once. Opening it in this browser signs you out of the dashboard.</p></>}
    </details>
    {screens.map((screen,index)=>{
      const title=screen.name||'Screen '+(index+1)
      return <div key={screen.id}><h3>{title}</h3>
      {editing===screen.id?<form onSubmit={async e=>{
        e.preventDefault();setBusy(true);setNotice('')
        try{await request(path,'PATCH',{device:screen.id,name:draft.trim()});setScreens(old=>old.map(d=>d.id===screen.id?{...d,name:draft.trim()}:d));setEditing('')}
        catch(err){setNotice(errorMessage(err))}finally{setBusy(false)}
      }}><label>Screen name<input autoFocus required maxLength={60} value={draft} onChange={e=>setDraft(e.target.value)}/></label>
        <button className="primary" disabled={busy||!draft.trim()}>Save name</button><button type="button" disabled={busy} onClick={()=>setEditing('')}>Cancel</button></form>:
        <button className="quiet" onClick={()=>{setDraft(screen.name||'');setEditing(screen.id)}}>Rename {title}</button>}
      <label>Viewing profile for {title}
      <select disabled={busy} value={screen.profile} onChange={async e=>{
        const profile=e.target.value
        setBusy(true);setNotice('')
        try{await request(path,'PATCH',{device:screen.id,profile});setScreens(old=>old.map(d=>d.id===screen.id?{...d,profile}:d))}
        catch(err){setNotice(errorMessage(err))}finally{setBusy(false)}
      }}><option value="">Waiting for assignment</option>{profiles.map(p=><option key={p.id} value={p.id}>{p.name}</option>)}</select>
    </label><label className="toggle"><input type="checkbox" disabled={busy} checked={screen.allow_start} onChange={async e=>{
      const allow_start=e.target.checked
      setBusy(true)
      try{await request(path,'PATCH',{device:screen.id,allow_start});setScreens(old=>old.map(d=>d.id===screen.id?{...d,allow_start}:d))}
      catch(err){setNotice(errorMessage(err))}finally{setBusy(false)}
    }}/> Allow PIN-protected starts on {title}</label><details><summary>Screen identifier</summary>{screen.id.slice(0,6)}</details></div>})}
    {(screens.length>0||code)&&<button disabled={busy} onClick={()=>change('DELETE')}>Disconnect all devices</button>}
    {notice&&<p role="status">{notice}</p>}

  </section>
}
