import {useCallback,useEffect,useState} from 'react'
import {ApiError,errorMessage,request} from './api'

type Folder={selected:string;path:string;folders:string[]}
type Place={name:string;path:string}
type Places={places:Place[];current:string;video_tools:boolean;video_tools_status?:string;video_tools_error?:string;video_tools_dir?:string;system:string}

// On the computer app, a parent first picks where the videos are (a folder or a drive),
// then which folder inside it. On a server install the videos folder is set at install.
export default function LibraryFolder({scanning,onScan,onReady}:{scanning:boolean;onScan:()=>void;onReady?:(ready:boolean)=>void}){
  const [folder,setFolder]=useState<Folder>()
  const [places,setPlaces]=useState<Places|null>()
  const [choosingPlace,setChoosingPlace]=useState(false)
  const [open,setOpen]=useState(false)
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const top=places?.current?places.current:'Shared media'
  const label=(path:string)=>path==='.'?top:top+' / '+path.split('/').join(' / ')
  const loadFolder=useCallback(async()=>{
    try{setFolder(await request<Folder>('media/library-folder'))}catch(e){setFolder(undefined);if(!(e instanceof ApiError&&e.status===503))setError(errorMessage(e))}
  },[])
  useEffect(()=>{
    let active=true
    request<Places>('media/places').then(result=>{if(active){setPlaces(result);setChoosingPlace(!result.current)}})
      .catch(e=>{if(active){setPlaces(null);if(!(e instanceof ApiError&&e.status===404))setError(errorMessage(e))}})
    void loadFolder()
    return ()=>{active=false}
  },[loadFolder])
  // While FFmpeg downloads, check back every few seconds.
  useEffect(()=>{
    if(places?.video_tools_status!=='downloading')return
    const timer=window.setInterval(()=>{request<Places>('media/places').then(result=>setPlaces(p=>p&&{...p,...result,current:p.current})).catch(()=>{/* Try again next time. */})},3000)
    return ()=>window.clearInterval(timer)
  },[places?.video_tools_status])
  async function retryVideoTools(){
    setBusy(true);setError('')
    try{
      const result=await request<{status:string;error:string}>('computer/video-tools','POST')
      setPlaces(p=>p&&{...p,video_tools:result.status==='ready',video_tools_status:result.status,video_tools_error:result.error})
    }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
  }
  // On the computer app, scanning makes sense only once a videos folder is chosen.
  useEffect(()=>{if(places!==undefined)onReady?.(!open&&!choosingPlace&&(places===null||Boolean(places.current)))},[places,open,choosingPlace,onReady])
  async function browse(path:string,save=false){
    setBusy(true);setError('')
    try{
      const result=save?await request<Folder>('media/library-folder','PUT',{path}):
        await request<Folder>('media/library-folder?path='+encodeURIComponent(path))
      setFolder(result);setOpen(!save)
      if(save)onScan()
    }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
  }
  async function choosePlace(place:Place){
    setBusy(true);setError('')
    try{
      const result=await request<{current:string}>('media/places','PUT',{path:place.path})
      setPlaces(p=>p&&{...p,current:result.current});setChoosingPlace(false)
      const inside=await request<Folder>('media/library-folder?path=.')
      setFolder(inside);setOpen(true)
    }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
  }
  if(places===undefined)return <p role="status">Loading…</p>
  return <div className="library-folder">
    {places&&!places.video_tools&&(places.video_tools_status==='downloading'?<div className="notice" role="status">
      <p><strong>FamilyTV is getting FFmpeg.</strong> It's a free program FamilyTV uses to read your videos. This takes a minute or two, and you can choose your videos folder meanwhile.</p>
    </div>:<div className="notice" role="alert">
      <p><strong>FamilyTV needs FFmpeg to read your videos.</strong> It's a free program that FamilyTV uses to check each video.</p>
      {places.video_tools_status==='failed'&&<p>{places.video_tools_error||'The download didn\'t work.'} <button disabled={busy} onClick={retryVideoTools}>Try again</button></p>}
      {places.system==='windows'?<p>You can also install it yourself: open the Start menu, type <strong>cmd</strong>, open Command Prompt, then type <code>winget install Gyan.FFmpeg</code> and press Enter. Then reload this page.</p>:
       places.system==='darwin'?<p>You can also download FFmpeg and ffprobe for Mac from <a href="https://ffmpeg.org/download.html" target="_blank" rel="noreferrer">ffmpeg.org</a> and put both files in {places.video_tools_dir?<code>{places.video_tools_dir}</code>:'the same folder as FamilyTV'}. Then reload this page.</p>:
       <p>You can also install the <strong>ffmpeg</strong> package from your system's software center. Then reload this page.</p>}
    </div>)}
    {places&&choosingPlace&&<fieldset><legend>Where are your videos?</legend>
      <ul className="place-list">{places.places.map(p=><li key={p.path}><button disabled={busy} onClick={()=>choosePlace(p)}><strong>{p.name}</strong><span className="hint">{p.path}</span></button></li>)}</ul>
      {!places.places.length&&<p>FamilyTV couldn't find any folders. Plug in the drive with your videos, then reload this page.</p>}
      {places.current&&<button className="quiet" disabled={busy} onClick={()=>setChoosingPlace(false)}>Cancel</button>}
    </fieldset>}
    {!choosingPlace&&folder&&<p>Videos folder: <strong>{label(folder.selected)}</strong></p>}
    {!choosingPlace&&!open&&<div className="folder-actions">
      {folder&&<button disabled={busy} onClick={()=>browse('.')}>Choose folder</button>}
      {places&&<button className={folder?'quiet':''} disabled={busy} onClick={()=>{setOpen(false);setChoosingPlace(true)}}>{places.current?'Choose a different place':'Choose where your videos are'}</button>}
    </div>}
    {!choosingPlace&&open&&folder&&<fieldset><legend>Choose the folder with your videos</legend>
      <p aria-live="polite">{label(folder.path)}</p>
      {folder.path!=='.'&&<button disabled={busy} onClick={()=>browse(folder.path.split('/').slice(0,-1).join('/')||'.')}>Back up a folder</button>}
      <ul>{folder.folders.map(name=><li key={name}><button disabled={busy} onClick={()=>browse(folder.path==='.'?name:folder.path+'/'+name)}>{name}</button></li>)}</ul>
      {!folder.folders.length&&<p>No folders inside this one.</p>}
      <button className="primary" disabled={busy||scanning} onClick={()=>browse(folder.path,true)}>Use this folder and find videos</button>
      <button disabled={busy} onClick={()=>{setOpen(false);setError('')}}>Cancel</button>
    </fieldset>}
    {error&&<p role="alert">{error}</p>}
  </div>
}
