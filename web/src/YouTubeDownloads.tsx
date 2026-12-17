import {useEffect,useRef,useState} from 'react'
import {ApiError,errorMessage,request} from './api'

type Job={id:string;link:string;kind:'video'|'playlist';state:'waiting'|'downloading'|'done'|'failed';imported:number;skipped:number;failed:number;titles?:string[];error?:string
  title?:string;percent:number;eta?:number;index?:number;count?:number;saving?:boolean}
type Batch={total:number;finished:number;failed:number;added:number;skipped:number;problems?:{link:string;reason:string}[]}
type Status={available:boolean;reason?:string;jobs:Job[];playlist_limit:number;rights_accepted?:boolean;batch?:Batch}
type Skip={link:string;reason:string}

function timeLeft(seconds?:number){
  if(!seconds)return ''
  if(seconds<60)return 'less than a minute left'
  const minutes=Math.round(seconds/60)
  return 'about '+minutes+(minutes===1?' minute':' minutes')+' left'
}
const plural=(n:number,one:string,many:string)=>n+' '+(n===1?one:many)

// Pulls every YouTube link out of any text, like a .txt file of saved links.
export function youtubeLinks(text:string){
  const found=text.match(/(?:https?:\/\/)?(?:[a-z0-9-]+\.)*(?:youtube\.com|youtu\.be)\/[^\s"'<>(){}[\],]+/gi)||[]
  return [...new Set(found.map(l=>/^https?:\/\//i.test(l)?l:'https://'+l))]
}

// One bar for everything added since the list was last empty, not a row per
// video: how many are done, the one downloading now, and what didn't work.
function Progress({batch,jobs}:{batch:Batch;jobs:Job[]}){
  const current=jobs.find(j=>j.state==='downloading')
  const active=!!current||jobs.some(j=>j.state==='waiting')
  const waiting=batch.total-batch.finished-(current?1:0)
  const part=current&&current.percent>=0&&!current.saving?Math.min(100,current.percent)/100:0
  const overall=Math.round((batch.finished+part)/Math.max(1,batch.total)*100)
  const name=current?.title||'a YouTube video'
  const now=current?['Now: '+name,current.kind==='playlist'&&current.index?'video '+current.index+(current.count?' of '+current.count:'')+' in a playlist':'',
    current.saving?'adding to your library':current.percent>=0?Math.round(current.percent)+'%':'',current.saving?'':timeLeft(current.eta)].filter(Boolean).join(' · '):''
  const counts=[plural(batch.added,'video added','videos added'),waiting>0?waiting+' waiting':'',batch.skipped?plural(batch.skipped,'was already in your library','were already in your library'):'',batch.failed?batch.failed+' didn’t work':''].filter(Boolean).join(' · ')
  const problems=batch.problems||[]
  return <div className={'download-progress'+(active?'':' finished')}>
    <div className="download-top">
      <strong>{active?`Downloading ${Math.min(batch.finished+1,batch.total)} of ${batch.total}`:batch.total===1?'Finished 1 link':`Finished all ${batch.total} links`}</strong>
      <span className="download-state">{overall}%</span>
    </div>
    <progress max={100} value={overall} aria-label="YouTube download progress"/>
    <span className="download-detail" role="status">{counts}</span>
    {now&&<span className="download-detail">{now}</span>}
    {problems.length>0&&<details className="download-problems"><summary>{batch.failed===1?'Show the one that didn’t work':`Show the ${batch.failed} that didn’t work`}</summary>
      <ul>{problems.map((p,i)=><li key={i}><span className="download-title">{p.link}</span>: {p.reason}</li>)}</ul>
      {batch.failed>problems.length&&<p className="hint">And {batch.failed-problems.length} more.</p>}
    </details>}
  </div>
}

// A parent pastes YouTube links, or picks a .txt file of them; the server
// downloads them one at a time into the library. The parent picked every link,
// so each video is approved for every child as soon as it downloads.
export default function YouTubeDownloads({refresh,compact=false}:{refresh:()=>void;compact?:boolean}){
  const [status,setStatus]=useState<Status>()
  const [link,setLink]=useState('')
  const [error,setError]=useState('')
  const [result,setResult]=useState<{added:number;skipped:Skip[]}>()
  const [busy,setBusy]=useState(false)
  const [revision,setRevision]=useState(0)
  const [rights,setRights]=useState(false)
  const seen=useRef('')
  const file=useRef<HTMLInputElement>(null)
  useEffect(()=>{
    let live=true
    let timer:ReturnType<typeof setTimeout>
    async function poll(){
      let delay=15000
      try{
        const next=await request<Status>('media/youtube')
        if(!live)return
        setStatus(next)
        const added=String(next.batch?.added??0)+':'+String(next.batch?.total??0)
        if(seen.current&&added!==seen.current)refresh()
        seen.current=added
        if(next.jobs.some(j=>j.state==='waiting'||j.state==='downloading'))delay=1500
      }catch(e){if(live)setError(errorMessage(e))}
      if(live)timer=setTimeout(poll,delay)
    }
    void poll()
    return()=>{live=false;clearTimeout(timer)}
  },[refresh,revision])
  async function add(fromFile?:string[]){
    // Any mix of spaces, commas and new lines separates pasted links.
    const links=fromFile??[...new Set(link.split(/[\s,]+/).filter(Boolean))]
    if(!links.length){setError(fromFile?'That file has no YouTube links in it.':'Paste at least one YouTube link first.');return}
    const needRights=!status?.rights_accepted
    if(needRights&&!rights){
      if(fromFile)setLink(links.join('\n'))
      setError('Tick the box first to say you have the right to keep these videos.');return
    }
    setBusy(true);setError('');setResult(undefined)
    const accept=needRights?{accept_rights:true}:{}
    let added=0,problem=''
    const skipped:Skip[]=[]
    try{
      // A big file goes in a few requests, so no list is too long.
      for(let i=0;i<links.length;i+=500){
        const part=links.slice(i,i+500)
        try{
          const r=await request<{jobs:unknown[];skipped:Skip[]}>('media/youtube','POST',{links:part,...(needRights&&!added?accept:{})})
          added+=r.jobs.length;skipped.push(...(r.skipped||[]))
        }catch(err){
          // A part with nothing to add says why; the rest still goes in.
          if(!(err instanceof ApiError)||err.status!==400||(needRights&&!added&&/Tick the box/.test(err.message)))throw err
          problem=err.message
          if(links.length>500)skipped.push(...part.map(l=>({link:l,reason:err.message})))
        }
      }
      if(!added){setError(problem||'Paste at least one YouTube link first.');return}
      if(needRights)setStatus(old=>old&&{...old,rights_accepted:true})
      setResult({added,skipped})
      setLink('');setRevision(n=>n+1)
    }
    catch(err){setError(errorMessage(err))}finally{setBusy(false)}
  }
  async function pickFile(f?:File){
    if(!f)return
    if(f.size>5_000_000){setError('That file is too big. Pick a text file under 5 MB.');return}
    const text=await f.text()
    if(file.current)file.current.value=''
    void add(youtubeLinks(text))
  }
  // Skipped lines are grouped by reason, so a long list stays one line.
  const reasons=new Map<string,number>()
  for(const s of result?.skipped||[])reasons.set(s.reason,(reasons.get(s.reason)||0)+1)
  const batch=status?.batch
  return <section className={'youtube-downloads'+(compact?' compact':'')} aria-labelledby="youtube-title">
    <h3 id="youtube-title" className={compact?'visually-hidden':undefined}>Add from YouTube</h3>
    {status&&!status.available?<p>{status.reason}</p>:<>
      {!compact&&<p>Paste links to videos or playlists, one per line, or pick a .txt file and Montessori takes every YouTube link in it. They download one at a time, with English captions when a video has them. A playlist adds its first {status?.playlist_limit??25} videos. Every child can watch them as soon as they download, and you can change that for any video later.</p>}
      {status?.rights_accepted
        ?<p className="hint">Only add videos you have the right to keep, like your own, ones with a Creative Commons license, or ones the owner said you can save. YouTube's terms don't allow downloading other videos.</p>
        :<label className="rights-check"><input type="checkbox" checked={rights} onChange={e=>setRights(e.target.checked)}/><span><strong>I have the right to keep these videos.</strong> They're my own, have a Creative Commons license, or the owner said I can save them. YouTube's terms don't allow downloading other videos.</span></label>}
      {/* Not a <form>: in setup this sits inside the page's own form, and a form
          inside a form made Add reload the page. */}
      <div className="youtube-form">
        <label>YouTube links<textarea rows={link.includes('\n')?6:2} inputMode="url" spellCheck={false} autoCapitalize="off" placeholder={'https://www.youtube.com/watch?v=…\nOne link per line, as many as you like.'} value={link} onChange={e=>setLink(e.target.value)}/></label>
        <div className="youtube-actions">
          <button type="button" onClick={()=>void add()} disabled={busy||!status}>{busy?'Adding…':'Add'}</button>
          <button type="button" className="secondary" onClick={()=>file.current?.click()} disabled={busy||!status}>Add from a .txt file</button>
          <input ref={file} type="file" accept=".txt,text/plain" hidden aria-label="Text file of links" onChange={e=>void pickFile(e.target.files?.[0])}/>
        </div>
      </div>
    </>}
    {error&&<p role="alert">{error}</p>}
    {result&&<div role="status" className={'notice'+(result.skipped.length?' warn':'')}>
      <p>{result.added===1?'Added 1 link.':`Added ${result.added} links.`}{result.skipped.length?` Skipped ${plural(result.skipped.length,'line','lines')}.`:''}</p>
      {reasons.size>0&&<details><summary>Why</summary><ul>{[...reasons].map(([reason,n])=><li key={reason}>{plural(n,'line','lines')}: {reason}</li>)}</ul></details>}
    </div>}
    {batch&&batch.total>0&&<Progress batch={batch} jobs={status?.jobs||[]}/>}
  </section>
}
