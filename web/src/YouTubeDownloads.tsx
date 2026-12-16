import {useEffect,useRef,useState} from 'react'
import {errorMessage,request} from './api'

type Job={id:string;link:string;kind:'video'|'playlist';state:'waiting'|'downloading'|'done'|'failed';imported:number;skipped:number;failed:number;titles?:string[];error?:string}
type Status={available:boolean;reason?:string;jobs:Job[];playlist_limit:number}

function describe(job:Job){
  const what=job.kind==='playlist'?'Playlist':'Video'
  if(job.state==='waiting')return what+' waiting to download.'
  if(job.state==='downloading')return what+' downloading. Added so far: '+job.imported+'.'
  if(job.state==='failed')return what+' not added. '+(job.error||'')
  const parts=['Added '+job.imported+(job.imported===1?' video':' videos')]
  if(job.skipped)parts.push(job.skipped+' already in your library')
  if(job.failed)parts.push(job.failed+' could not be added')
  return parts.join(', ')+'. '+(job.error||'')
}

// A parent pastes a YouTube link; the server downloads it into the library,
// where it waits for approval like any other new video.
export default function YouTubeDownloads({refresh}:{refresh:()=>void}){
  const [status,setStatus]=useState<Status>()
  const [link,setLink]=useState('')
  const [error,setError]=useState('')
  const [busy,setBusy]=useState(false)
  const [revision,setRevision]=useState(0)
  const seen=useRef('')
  useEffect(()=>{
    let live=true
    let timer:ReturnType<typeof setTimeout>
    async function poll(){
      let delay=15000
      try{
        const next=await request<Status>('media/youtube')
        if(!live)return
        setStatus(next)
        const added=next.jobs.map(j=>j.id+':'+j.imported).join()
        if(seen.current&&added!==seen.current)refresh()
        seen.current=added
        if(next.jobs.some(j=>j.state==='waiting'||j.state==='downloading'))delay=2000
      }catch(e){if(live)setError(errorMessage(e))}
      if(live)timer=setTimeout(poll,delay)
    }
    void poll()
    return()=>{live=false;clearTimeout(timer)}
  },[refresh,revision])
  async function add(e:React.FormEvent){
    e.preventDefault()
    setBusy(true);setError('')
    try{await request('media/youtube','POST',{link});setLink('');setRevision(n=>n+1)}
    catch(err){setError(errorMessage(err))}finally{setBusy(false)}
  }
  return <section className="youtube-downloads" aria-labelledby="youtube-title">
    <h3 id="youtube-title">Add from YouTube</h3>
    {status&&!status.available?<p>{status.reason}</p>:<>
      <p>Paste a link to one video or a playlist. FamilyTV saves it on your server, with English captions when the video has them. A playlist adds its first {status?.playlist_limit??25} videos. New videos wait in the approval queue like any other.</p>
      <p className="hint">Only add videos you have the right to keep, like your own, ones with a Creative Commons license, or ones the owner said you can save. YouTube's terms don't allow downloading other videos.</p>
      <form onSubmit={add} className="inline-form">
        <label>YouTube link<input type="url" required inputMode="url" placeholder="https://www.youtube.com/watch?v=…" value={link} onChange={e=>setLink(e.target.value)}/></label>
        <button disabled={busy||!status}>Add to library</button>
      </form>
    </>}
    {error&&<p role="alert">{error}</p>}
    {status&&status.jobs.length>0&&<ul className="download-list" aria-label="YouTube downloads">
      {status.jobs.map(job=><li key={job.id} className={'download-'+job.state}>
        <span className="download-link">{job.link.replace('https://www.','')}</span>
        <span role={job.state==='downloading'?'status':undefined}>{describe(job)}</span>
        {job.titles&&job.titles.length>0&&<small>{job.titles.slice(0,3).join(' · ')}{job.titles.length>3?' and '+(job.titles.length-3)+' more':''}</small>}
      </li>)}
    </ul>}
  </section>
}
