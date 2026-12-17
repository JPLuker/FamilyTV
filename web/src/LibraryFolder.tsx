import {useCallback,useEffect,useState} from 'react'
import {ApiError,errorMessage,request} from './api'
import FolderPicker,{folderLabel,videoCount,type Pick} from './FolderPicker'

export type Folder={selected:string;path:string;folders:string[]}
export type Place={name:string;path:string;kind?:'folder'|'drive';size?:number}
export type Offer={version:string;built_by:string;license:string;license_url:string;source_url:string;release_url:string;size_mb:number;rosetta:boolean}
export type Places={places:Place[];current:string;video_tools:boolean;video_tools_status?:string;video_tools_error?:string;video_tools_dir?:string;video_tools_offer?:Offer|null;system:string}

// The videos folder: what it is now, and a picker to change it. On the
// computer app the picker shows this computer's folders and drives; on a
// server install, the folders inside the server's media folder.
export default function LibraryFolder({scanning,onScan,onReady}:{scanning:boolean;onScan:()=>void;onReady?:(ready:boolean)=>void}){
  const [folder,setFolder]=useState<Folder>()
  const [places,setPlaces]=useState<Places|null>()
  const [open,setOpen]=useState(false)
  const [pick,setPick]=useState<Pick>()
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const loadFolder=useCallback(async()=>{
    try{setFolder(await request<Folder>('media/library-folder'))}catch(e){setFolder(undefined);if(!(e instanceof ApiError&&e.status===503))setError(errorMessage(e))}
  },[])
  useEffect(()=>{
    let active=true
    request<Places>('media/places').then(result=>{if(active){setPlaces(result);if(!result.current)setOpen(true)}})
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
  async function downloadVideoTools(){
    setBusy(true);setError('')
    try{
      const result=await request<{status:string;error:string}>('computer/video-tools','POST')
      setPlaces(p=>p&&{...p,video_tools:result.status==='ready',video_tools_status:result.status,video_tools_error:result.error})
    }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
  }
  // On the computer app, scanning makes sense only once a videos folder is chosen.
  useEffect(()=>{if(places!==undefined)onReady?.(!open&&(places===null||Boolean(places.current)))},[places,open,onReady])
  const onPick=useCallback((p:Pick|undefined)=>setPick(p),[])
  async function choose(){
    if(!pick)return
    setBusy(true);setError('')
    try{
      if(places&&pick.place!==places.current){
        const result=await request<{current:string}>('media/places','PUT',{path:pick.place})
        setPlaces(p=>p&&{...p,current:result.current})
      }
      setFolder(await request<Folder>('media/library-folder','PUT',{path:pick.path}))
      setOpen(false);onScan()
    }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
  }
  if(places===undefined)return <p role="status">Loading…</p>
  const current=places?.current??''
  return <div className="library-folder">
    {places&&!places.video_tools&&(places.video_tools_status==='downloading'?<div className="notice" role="status">
      <p><strong>Montessori is getting FFmpeg.</strong> This takes a minute or two, and you can choose your videos folder meanwhile.</p>
    </div>:<VideoToolsOffer places={places} busy={busy} onDownload={downloadVideoTools}/>)}
    {!open&&<div className="folder-now">
      <span className="folder-now-icon" aria-hidden="true">📂</span>
      <div>
        <p className="folder-now-label">Videos folder</p>
        <p className="folder-now-name" title={current||undefined}>{folder?folderLabel(places?.places,current,folder.selected):'Not chosen yet'}</p>
      </div>
      <button type="button" disabled={busy||scanning} onClick={()=>setOpen(true)}>Change folder</button>
    </div>}
    {open&&<div className="folder-choose">
      <FolderPicker places={places?.places??null} startPlace={current} startPath={folder?.selected??'.'} onPick={onPick}/>
      <div className="folder-actions">
        <button type="button" className="primary" disabled={busy||scanning||!pick} onClick={choose}>{pick?.videos?`Use this folder (${videoCount(pick.videos,pick.more)})`:'Use this folder'}</button>
        {(current||folder)&&<button type="button" disabled={busy} onClick={()=>{setOpen(false);setError('')}}>Cancel</button>}
      </div>
    </div>}
    {error&&<p role="alert">{error}</p>}
  </div>
}

// Before FFmpeg downloads, the parent sees what it is, who built it, its
// license and where its source code is, and chooses whether to download it.
// The setup shows the same words on a page of their own.
export function VideoToolsDetails({places}:{places:Places}){
  const offer=places.video_tools_offer
  const failed=places.video_tools_status==='failed'
  return <>
    {offer&&<>
      <p>Montessori can download FFmpeg {offer.version} for you, about {offer.size_mb} MB. This copy was built by {offer.built_by} and is shared through the ffmpeg-static project on GitHub. Montessori checks the download against a fingerprint before using it, and nothing downloads until you choose to.</p>
      {offer.rosetta&&<p>This copy is made for Intel Macs. Macs with Apple chips run it with Apple's Rosetta, and Montessori tells you how to add Rosetta if your Mac needs it.</p>}
      <p>FFmpeg is free software under the <a href={offer.license_url} target="_blank" rel="noreferrer">{offer.license}</a>. You don't need to agree to anything to use it. The license lets anyone use, share and change FFmpeg, and anyone who shares it must also offer its source code. Here is the <a href={offer.source_url} target="_blank" rel="noreferrer">source code for FFmpeg {offer.version}</a> and <a href={offer.release_url} target="_blank" rel="noreferrer">where the download comes from</a>.</p>
      {failed&&<p className="problem">{places.video_tools_error||'The download didn\'t work.'}</p>}
    </>}
    {places.system==='windows'?<p>Or install it yourself: open the Start menu, type <strong>cmd</strong>, open Command Prompt, then type <code>winget install Gyan.FFmpeg</code> and press Enter. Then reload this page.</p>:
     places.system==='darwin'?<p>Or download FFmpeg and ffprobe for Mac from <a href="https://ffmpeg.org/download.html" target="_blank" rel="noreferrer">ffmpeg.org</a> and put both files in {places.video_tools_dir?<code>{places.video_tools_dir}</code>:'the same folder as Montessori'}. Then reload this page.</p>:
     <p>Or install the <strong>ffmpeg</strong> package from your system's software center. Then reload this page.</p>}
  </>
}

function VideoToolsOffer({places,busy,onDownload}:{places:Places;busy:boolean;onDownload:()=>void}){
  const failed=places.video_tools_status==='failed'
  return <div className="notice warn" role={failed?'alert':undefined}>
    <p><strong>Montessori needs FFmpeg to read your videos.</strong> FFmpeg is a free program made by the FFmpeg project, not by Montessori.</p>
    <VideoToolsDetails places={places}/>
    {places.video_tools_offer&&<button className="primary" disabled={busy} onClick={onDownload}>{failed?'Try the download again':'Download FFmpeg'}</button>}
  </div>
}
