import {useEffect,useLayoutEffect,useRef,useState} from 'react'
import {errorMessage,request} from './api'
import type {Metadata} from './CatalogTools'
export type Review={age_band?:string;category?:string;goal?:string;reviewer?:string;reference?:string;confidence?:string;together?:string;activity?:string;profiles:string[]|null;subject:string;audio_description:string;caption_quality:string}
export type ReviewedMedia={review_version?:number;reviewed?:boolean;streams?:{codec_type:string;codec_name?:string}[];metadata:Metadata;id:string;title:string;path:string;duration_seconds:number;captions:boolean;review:Review}
export default function MediaReview({item,saved,close}:{item:ReviewedMedia;saved:(m:ReviewedMedia)=>void;close:()=>void}){
  const dialog=useRef<HTMLDialogElement>(null)
  useLayoutEffect(()=>{
    const modal=dialog.current!
    modal.showModal()
    return ()=>modal.close()
  },[])
  const [profiles,setProfiles]=useState<{id:string;name:string;kind?:string}[]>([])
  const [error,setError]=useState('')
  const [ready,setReady]=useState(false)
  const [busy,setBusy]=useState(false)
  const [review,setReview]=useState<Review>({...item.review,profiles:item.review.profiles||[],audio_description:item.review.audio_description||'unknown',caption_quality:item.review.caption_quality||'unknown'})
  useEffect(()=>{let active=true;request<{profiles:{id:string;name:string;kind?:string}[]}>('profiles').then(result=>{
    if(active){
      setProfiles(result.profiles)
      setReview(old=>({...old,profiles:old.profiles?.filter(id=>result.profiles.some(p=>p.id===id))||[]}))
      setReady(true)
    }
  }).catch(e=>{if(active)setError(errorMessage(e))});return()=>{active=false}},[])
  async function submit(e:React.FormEvent){
    e.preventDefault();setBusy(true);setError('')
    try{saved(await request<ReviewedMedia>('media/'+item.id+'/review','PUT',{...review,expected_version:item.review_version||0}))}catch(e){setError(errorMessage(e))}finally{setBusy(false)}
  }
  return <dialog ref={dialog} className="review-dialog" aria-labelledby="media-review-heading" onCancel={e=>{e.preventDefault();if(!busy)close()}}>
    <form onSubmit={submit}><div className="review-heading"><h3 id="media-review-heading" tabIndex={-1} autoFocus>Review {item.title}</h3><button type="button" onClick={close} disabled={busy} aria-label="Close review">Close</button></div>
    <fieldset className="who-watches"><legend>Who can watch this?</legend>{profiles.filter(p=>p.kind!=='together').map(p=><label className="chip-toggle" key={p.id}>
      <input type="checkbox" checked={review.profiles?.includes(p.id)||false} onChange={e=>setReview({...review,profiles:e.target.checked?[...(review.profiles||[]),p.id]:(review.profiles||[]).filter(id=>id!==p.id)})}/><span>{p.name}</span></label>)}
      {ready&&!profiles.length&&<p>Create a child profile to approve this video.</p>}
      {ready&&profiles.length>0&&!review.profiles?.length&&<p className="notice warn">Nobody can watch this yet. Tick a child to approve it.</p>}</fieldset>
    <label>Subject<input maxLength={100} value={review.subject} onChange={e=>setReview({...review,subject:e.target.value})}/></label>
    {!item.reviewed&&review.subject&&review.subject===item.review.subject&&<p className="hint">Suggested from the title. Change it if it’s wrong.</p>}
    {([['caption_quality','Caption quality'],['audio_description','Audio description in the default soundtrack']] as const).map(([key,label])=><label key={key}>{label}
      <select value={review[key]} onChange={e=>setReview({...review,[key]:e.target.value})}>
        <option value="unknown">Unknown</option><option value="verified" disabled={key==='caption_quality'&&!item.captions}>Verified by parent</option><option value="missing">Missing</option>
      </select></label>)}
    <details><summary>Education and family notes</summary>
      <label>Suggested age band<select value={review.age_band||''} onChange={e=>setReview({...review,age_band:e.target.value})}><option value="">Unspecified</option>{['2-4','5-7','8-11','12-14','15-17'].map(b=><option key={b}>{b}</option>)}</select></label>
      {([['category','Custom category'],['goal','Claimed learning goal'],['reviewer','Reviewer'],['reference','Source or trusted review reference'],['together','Co-viewing tip'],['activity','Off-screen activity']] as const).map(([key,label])=><label key={key}>{label}<input maxLength={400} value={review[key]||''} onChange={e=>setReview({...review,[key]:e.target.value})}/></label>)}
      <label>Learning goal evidence<select value={review.confidence||''} onChange={e=>setReview({...review,confidence:e.target.value})}><option value="">Unknown</option><option value="described">Content description</option><option value="source-reviewed">Source checked by reviewer</option></select></label>
    </details>
    {error&&<p role="alert">{error}</p>}
    <button disabled={busy||!ready}>{review.profiles?.length?'Save and approve':'Save without approving'}</button><button type="button" disabled={busy} onClick={close}>Cancel review</button></form></dialog>
}
