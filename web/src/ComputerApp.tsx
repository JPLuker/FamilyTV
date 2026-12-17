import {useEffect,useState} from 'react'
import {ApiError,errorMessage,request} from './api'

type Computer={autostart:boolean;can_manage:boolean;on_this_computer:boolean;system:string;packaged?:string}

// On the computer app: Montessori runs in the background and starts with the
// computer. This is where a parent sees that, turns start-up off, stops it,
// or takes it off the computer.
export default function ComputerApp({onExpired}:{onExpired:()=>void}){
  const [computer,setComputer]=useState<Computer|null>()
  const [busy,setBusy]=useState(false)
  const [message,setMessage]=useState('')
  const [ended,setEnded]=useState<'stopped'|'removed'>()
  const [removing,setRemoving]=useState(false)
  const [deleteData,setDeleteData]=useState(false)
  useEffect(()=>{
    let active=true
    request<{computer?:Computer|null}>('admin').then(r=>{if(active)setComputer(r.computer??null)}).catch(()=>{if(active)setComputer(null)})
    return ()=>{active=false}
  },[])
  if(!computer||!computer.can_manage)return null
  async function act(path:string,body?:unknown){
    setBusy(true);setMessage('')
    try{return await request<Record<string,unknown>>('computer/'+path,'POST',body)}
    catch(e){if(e instanceof ApiError&&e.status===401)onExpired();else setMessage(errorMessage(e));return undefined}
    finally{setBusy(false)}
  }
  async function toggleStartup(on:boolean){
    if(await act('autostart',{on}))setComputer(c=>c&&{...c,autostart:on})
  }
  if(ended==='stopped')return <details id="computer-app" open><summary className="setting-row"><span className="row-icon" aria-hidden="true">🖥️</span><span className="row-text"><strong>Montessori on this computer</strong><span>Start-up, stop, or remove Montessori</span></span></summary>
    <p role="status"><strong>Montessori has stopped.</strong> Phones and TVs can't use it until you start it again.</p>
    <p>To start it, open the Montessori file you downloaded{computer.autostart?', or restart this computer':''}.</p>
  </details>
  if(ended==='removed')return <details id="computer-app" open><summary className="setting-row"><span className="row-icon" aria-hidden="true">🖥️</span><span className="row-text"><strong>Montessori on this computer</strong><span>Start-up, stop, or remove Montessori</span></span></summary>
    <p role="status"><strong>Montessori is removed from this computer.</strong> Your videos weren't touched.</p>
    <p>{deleteData?'Your profiles, history and settings were deleted too. ':'Your profiles, history and settings are kept, in case you install Montessori again. '}{computer.packaged==='deb'?<>To take the program itself off, run <code>sudo apt remove montessori</code>.</>:'You can also delete the Montessori file you downloaded.'}</p>
  </details>
  return <details id="computer-app"><summary className="setting-row"><span className="row-icon" aria-hidden="true">🖥️</span><span className="row-text"><strong>Montessori on this computer</strong><span>Start-up, stop, or remove Montessori</span></span></summary>
    <p>Montessori is running. It keeps running after you close this page, so phones and TVs can use it while this computer is on.</p>
    {!computer.on_this_computer?<p>To change start-up, stop or remove Montessori, open this dashboard on the computer that runs it.</p>:<>
      <label className="toggle"><input type="checkbox" checked={computer.autostart} disabled={busy} onChange={e=>toggleStartup(e.target.checked)}/> Start Montessori when this computer starts</label>
      {!removing&&<div className="folder-actions">
        <button disabled={busy} onClick={async()=>{if(await act('stop'))setEnded('stopped')}}>Stop Montessori</button>
        <button className="quiet" disabled={busy} onClick={()=>setRemoving(true)}>Remove Montessori from this computer</button>
      </div>}
      {removing&&<fieldset><legend>Remove Montessori from this computer?</legend>
        <p>Montessori stops, won't start with this computer, and {computer.packaged==='deb'?'FFmpeg is deleted. The program stays until you remove the montessori package':'its program is deleted'}. Phones and TVs won't be able to use it. Your videos aren't touched.</p>
        <label className="toggle"><input type="checkbox" checked={deleteData} disabled={busy} onChange={e=>setDeleteData(e.target.checked)}/> Also delete profiles, viewing history and settings</label>
        <button className="danger" disabled={busy} onClick={async()=>{if(await act('remove',{delete_data:deleteData}))setEnded('removed')}}>Remove Montessori</button>
        <button disabled={busy} onClick={()=>{setRemoving(false);setDeleteData(false)}}>Cancel</button>
      </fieldset>}
    </>}
    {message&&<p role="alert">{message}</p>}
  </details>
}
