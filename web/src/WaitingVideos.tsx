import {useEffect,useState} from 'react'
import {errorMessage,request} from './api'
import type {ReviewedMedia} from './MediaReview'

type Child={id:string;name:string;kind?:string}

// A video waits until at least one child may watch it.
export const isWaiting=(m:ReviewedMedia)=>!m.review.profiles?.length

// Every video nobody can watch yet, in one place, with one choice of who can
// watch them and one press to approve. Details stay one tap away.
export default function WaitingVideos({media,refresh,review}:{media:ReviewedMedia[];refresh:()=>void;review:(m:ReviewedMedia)=>void}){
  const waiting=media.filter(isWaiting)
  const [children,setChildren]=useState<Child[]>()
  const [who,setWho]=useState<string[]>()
  const [all,setAll]=useState(false)
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const [notice,setNotice]=useState('')
  useEffect(()=>{
    let live=true
    request<{profiles:Child[]|null}>('profiles').then(r=>{
      if(!live)return
      const list=(r.profiles||[]).filter(p=>p.kind!=='together')
      setChildren(list);setWho(old=>old?old.filter(id=>list.some(c=>c.id===id)):list.map(c=>c.id))
    }).catch(e=>{if(live)setError(errorMessage(e))})
    return ()=>{live=false}
  },[media.length])
  async function approve(items:ReviewedMedia[]){
    if(!who?.length)return
    setBusy(true);setError('');setNotice('')
    try{
      const ids=items.map(m=>m.id)
      for(const profile of who)for(let i=0;i<ids.length;i+=100)
        await request('approvals','POST',{ids:ids.slice(i,i+100),profile,action:'approve'})
      const names=who.map(id=>children?.find(c=>c.id===id)?.name).filter(Boolean).join(', ')
      setNotice(items.length===1?'Approved '+items[0].title+' for '+names+'.':'Approved '+items.length+' videos for '+names+'.')
      refresh()
    }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
  }
  if(!waiting.length)return notice?<p className="notice" role="status">{notice}</p>:null
  const shown=all?waiting:waiting.slice(0,6)
  return <section className="waiting-videos" aria-labelledby="waiting-title">
    <div className="waiting-head">
      <h3 id="waiting-title">{waiting.length===1?'1 video is waiting for you':waiting.length+' videos are waiting for you'}</h3>
      <p className="hint">Nobody can watch {waiting.length===1?'it':'them'} until you say who can.</p>
    </div>
    {children&&!children.length?<p>Add a child under Children first, then approve videos for them.</p>:<>
      <fieldset className="who-watches" disabled={busy}>
        <legend>Who can watch {waiting.length===1?'it':'them'}?</legend>
        {(children||[]).map(c=><label key={c.id} className="chip-toggle"><input type="checkbox" checked={who?.includes(c.id)||false} onChange={e=>setWho(e.target.checked?[...(who||[]),c.id]:(who||[]).filter(id=>id!==c.id))}/><span>{c.name}</span></label>)}
      </fieldset>
      <ul className="video-rows">{shown.map(m=><li key={m.id} className="video-row">
        <div className="video-row-text"><strong>{m.title}</strong><span className="hint">{[m.review.subject,Math.ceil(m.duration_seconds/60)+' min'].filter(Boolean).join(' · ')}</span></div>
        <div className="video-row-actions">
          <button type="button" className="quiet" disabled={busy} onClick={()=>review(m)} aria-label={'Details for '+m.title}>Details</button>
          <button type="button" disabled={busy||!who?.length} onClick={()=>void approve([m])} aria-label={'Approve '+m.title}>Approve</button>
        </div>
      </li>)}</ul>
      {waiting.length>shown.length&&<button type="button" className="quiet" onClick={()=>setAll(true)}>Show all {waiting.length}</button>}
      <button type="button" className="primary" disabled={busy||!who?.length} onClick={()=>void approve(waiting)}>{busy?'Approving…':waiting.length===1?'Approve it':'Approve all '+waiting.length}</button>
      {!who?.length&&<p className="hint">Tick at least one child to approve.</p>}
    </>}
    {notice&&<p role="status">{notice}</p>}
    {error&&<p role="alert">{error}</p>}
  </section>
}
