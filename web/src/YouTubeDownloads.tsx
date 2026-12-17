import {useEffect,useRef,useState} from 'react'
import {errorMessage,request} from './api'

type Job={id:string;link:string;kind:'video'|'playlist';state:'waiting'|'downloading'|'done'|'failed';imported:number;skipped:number;failed:number;titles?:string[];error?:string
  title?:string;percent:number;eta?:number;index?:number;count?:number;saving?:boolean;profiles?:string[]}
type Status={available:boolean;reason?:string;jobs:Job[];playlist_limit:number}
type Child={id:string;name:string;kind?:string}

function timeLeft(seconds?:number){
  if(!seconds)return ''
  if(seconds<60)return 'less than a minute left'
  const minutes=Math.round(seconds/60)
  return 'about '+minutes+(minutes===1?' minute':' minutes')+' left'
}

// What the parent sees for one link: its name once YouTube tells us, where it
// is in line, how far along it is, and how it ended.
function JobRow({job,place,children}:{job:Job;place:number;children:Child[]}){
  const name=job.title||(job.titles?.length===1?job.titles[0]:'')||(job.kind==='playlist'?'A YouTube playlist':'A YouTube video')
  const who=(job.profiles||[]).map(id=>children.find(c=>c.id===id)?.name).filter(Boolean)
  const percent=Math.max(0,Math.min(100,Math.round(job.percent)))
  const known=job.percent>=0
  let state:string,detail=''
  switch(job.state){
  case 'waiting':state='Waiting';detail=place>1?place+' in line':'Next in line';break
  case 'downloading':
    state=job.saving?'Adding to your library':'Downloading'
    detail=[job.kind==='playlist'&&job.index?'Video '+job.index+(job.count?' of '+job.count:''):'',job.saving?'':known?percent+'%':'',job.saving?'':timeLeft(job.eta)].filter(Boolean).join(' · ')
    break
  case 'failed':state='Didn’t work';detail=job.error||'';break
  default:{
    state='Added'
    const parts=[job.imported+(job.imported===1?' video':' videos')]
    if(job.skipped)parts.push(job.skipped+' already in your library')
    if(job.failed)parts.push(job.failed+' couldn’t be added')
    detail=parts.join(' · ')+(job.error?'. '+job.error:'')
  }
  }
  const approved=job.state!=='failed'&&who.length?'Approved for '+who.join(', '):job.state==='done'&&job.imported?'Waiting for you to approve':''
  return <li className={'download-row download-'+job.state}>
    <div className="download-top">
      <strong className="download-title">{name}</strong>
      <span className={'download-state state-'+job.state}>{state}</span>
    </div>
    {job.state==='downloading'&&<progress max={100} value={job.saving||!known?undefined:percent} aria-label={'Download progress for '+name}/>}
    {detail&&<span className="download-detail" role={job.state==='downloading'?'status':undefined}>{detail}</span>}
    {job.state==='done'&&job.titles&&job.titles.length>1&&<small className="download-detail">{job.titles.slice(0,3).join(' · ')}{job.titles.length>3?' and '+(job.titles.length-3)+' more':''}</small>}
    {approved&&<small className="download-detail">{approved}</small>}
  </li>
}

// A parent pastes a YouTube link; the server downloads it into the library.
// Choosing children here approves the videos for them, so they skip the queue.
const maxLinks=50

export default function YouTubeDownloads({refresh,compact=false}:{refresh:()=>void;compact?:boolean}){
  const [status,setStatus]=useState<Status>()
  const [link,setLink]=useState('')
  const [error,setError]=useState('')
  const [result,setResult]=useState<{added:number;skipped:{link:string;reason:string}[]}>()
  const [busy,setBusy]=useState(false)
  const [revision,setRevision]=useState(0)
  const [children,setChildren]=useState<Child[]>([])
  const [who,setWho]=useState<string[]>()
  const seen=useRef('')
  useEffect(()=>{
    if(compact)return
    let live=true
    request<{profiles:Child[]|null}>('profiles').then(r=>{
      if(!live)return
      const list=(r.profiles||[]).filter(p=>p.kind!=='together')
      setChildren(list)
      setWho(old=>old??list.map(c=>c.id))
    }).catch(()=>{/* Without the list, new videos wait for approval. */})
    return ()=>{live=false}
  },[compact,revision])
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
        if(next.jobs.some(j=>j.state==='waiting'||j.state==='downloading'))delay=1500
      }catch(e){if(live)setError(errorMessage(e))}
      if(live)timer=setTimeout(poll,delay)
    }
    void poll()
    return()=>{live=false;clearTimeout(timer)}
  },[refresh,revision])
  async function add(e:React.FormEvent){
    e.preventDefault()
    // Any mix of spaces, commas and new lines separates links, so a pasted list works.
    const links=[...new Set(link.split(/[\s,]+/).filter(Boolean))]
    if(!links.length)return
    setBusy(true);setError('');setResult(undefined)
    const profiles=compact?[]:who||[]
    try{
      if(links.length===1){await request('media/youtube','POST',{link:links[0],profiles});setResult({added:1,skipped:[]})}
      else{
        const r=await request<{jobs:unknown[];skipped:{link:string;reason:string}[]}>('media/youtube','POST',{links,profiles})
        setResult({added:r.jobs.length,skipped:r.skipped||[]})
      }
      setLink('');setRevision(n=>n+1)
    }
    catch(err){setError(errorMessage(err))}finally{setBusy(false)}
  }
  const jobs=status?.jobs||[]
  const waiting=jobs.filter(j=>j.state==='waiting').reverse()
  const shown=compact?jobs.slice(0,4):jobs
  return <section className={'youtube-downloads'+(compact?' compact':'')} aria-labelledby="youtube-title">
    <h3 id="youtube-title" className={compact?'visually-hidden':undefined}>Add from YouTube</h3>
    {status&&!status.available?<p>{status.reason}</p>:<>
      {!compact&&<p>Paste a link to a video or a playlist, or a whole list of links, one per line. Montessori saves it on this computer, with English captions when the video has them. A playlist adds its first {status?.playlist_limit??25} videos.</p>}
      <p className="hint">Only add videos you have the right to keep, like your own, ones with a Creative Commons license, or ones the owner said you can save. YouTube's terms don't allow downloading other videos.</p>
      <form onSubmit={add} className="youtube-form">
        <label>YouTube links<textarea required rows={link.includes('\n')?6:2} inputMode="url" spellCheck={false} autoCapitalize="off" placeholder={'https://www.youtube.com/watch?v=…\nOne link per line. Up to '+maxLinks+'.'} value={link} onChange={e=>setLink(e.target.value)}/></label>
        {!compact&&children.length>0&&<fieldset className="who-watches">
          <legend>Who can watch these?</legend>
          {children.map(c=><label key={c.id} className="chip-toggle"><input type="checkbox" checked={who?.includes(c.id)||false} onChange={e=>setWho(e.target.checked?[...(who||[]),c.id]:(who||[]).filter(id=>id!==c.id))}/><span>{c.name}</span></label>)}
          <p className="hint">{who?.length?'They’re approved as soon as they download. You can change this for any video later.':'Nobody ticked: the videos wait for you to approve them.'}</p>
        </fieldset>}
        <button disabled={busy||!status}>{busy?'Adding…':'Add'}</button>
      </form>
    </>}
    {error&&<p role="alert">{error}</p>}
    {result&&<div role="status" className={'notice'+(result.skipped.length?' warn':'')}>
      <p>{result.added===1?'Added 1 link.':`Added ${result.added} links.`}{result.skipped.length?` Skipped ${result.skipped.length}:`:''}</p>
      {result.skipped.length>0&&<ul>{result.skipped.map((s,i)=><li key={i}><span className="download-title">{s.link}</span>: {s.reason}</li>)}</ul>}
    </div>}
    {shown.length>0&&<ul className="download-list" aria-label="YouTube downloads">
      {shown.map(job=><JobRow key={job.id} job={job} children={children} place={waiting.indexOf(job)+1}/>)}
    </ul>}
  </section>
}
