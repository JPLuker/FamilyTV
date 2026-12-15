import {useEffect,useState} from 'react'
import {ApiError,errorMessage,request} from './api'
import type {Fact} from './FactLibrary'
import type {ReviewedMedia} from './MediaReview'

type Step={kind:'video'|'fact';id:string}
type Lesson={id:string;profile:string;title:string;steps:Step[]}
type Profile={id:string;name:string;kind?:string}

export default function Lessons({onExpired,revision}:{onExpired:()=>void;revision:number}){
  const [profiles,setProfiles]=useState<Profile[]>([])
  const [lessons,setLessons]=useState<Lesson[]>([])
  const [media,setMedia]=useState<ReviewedMedia[]>([])
  const [facts,setFacts]=useState<Fact[]>([])
  const [draft,setDraft]=useState<Omit<Lesson,'id'>>({profile:'',title:'',steps:[]})
  const [editing,setEditing]=useState<string>()
  const [factSearch,setFactSearch]=useState('')
  const [busy,setBusy]=useState(false)
  const [notice,setNotice]=useState('')
  const [error,setError]=useState('')
  const [reload,setReload]=useState(0)
  useEffect(()=>{
    let active=true
    Promise.all([request<{profiles:Profile[]}>('profiles'),request<{lessons:Lesson[]}>('lessons'),request<{media:ReviewedMedia[]}>('media'),request<{facts:Fact[]}>('facts')])
      .then(([p,l,m,f])=>{if(!active)return;setProfiles(p.profiles.filter(x=>x.kind==='classroom'));setLessons(l.lessons);setMedia(m.media);setFacts(f.facts.filter(x=>!x.hidden))})
      .catch(e=>{if(!active)return;if(e instanceof ApiError&&e.status===401)onExpired();else setError(errorMessage(e))})
    return ()=>{active=false}
  },[revision,reload,onExpired])
  const classroom=draft.profile||profiles[0]?.id||''
  const approved=media.filter(m=>m.review.profiles?.includes(classroom))
  const label=(step:Step)=>step.kind==='video'?'Video: '+(media.find(m=>m.id===step.id)?.title||'Removed video'):'Fact: '+(facts.find(f=>f.id===step.id)?.text||'Hidden or removed fact')
  const term=factSearch.trim().toLowerCase()
  const factChoices=term?facts.filter(f=>(f.text+' '+f.subject).toLowerCase().includes(term)).slice(0,8):[]
  function add(step:Step){setDraft(d=>({...d,profile:classroom,steps:[...d.steps,step]}))}
  function move(index:number,by:number){setDraft(d=>{const steps=[...d.steps];const [step]=steps.splice(index,1);steps.splice(index+by,0,step);return {...d,steps}})}
  async function mutate(work:()=>Promise<string>){
    setBusy(true);setError('');setNotice('')
    try{setNotice(await work());setReload(n=>n+1)}
    catch(e){if(e instanceof ApiError&&e.status===401)onExpired();else setError(errorMessage(e))}
    finally{setBusy(false)}
  }
  if(!profiles.length)return <section aria-labelledby="lessons-heading"><h2 id="lessons-heading">Classroom lessons</h2>
    <p>To build lessons, set a profile’s type to Classroom under Child profiles.</p>{error&&<p role="alert">{error}</p>}</section>
  return <section aria-labelledby="lessons-heading">
    <h2 id="lessons-heading">Classroom lessons</h2>
    <p>A lesson is a list of approved videos and facts that the teacher moves through. Nothing plays until someone chooses Play.</p>
    <ul>{lessons.map(l=><li key={l.id}><strong>{l.title}</strong> · {profiles.find(p=>p.id===l.profile)?.name||'Removed profile'} · {l.steps.length} steps
      <div className="actions">
        <button disabled={busy} aria-label={'Edit lesson '+l.title} onClick={()=>{setEditing(l.id);setDraft({profile:l.profile,title:l.title,steps:l.steps})}}>Edit</button>
        <button disabled={busy} aria-label={'Delete lesson '+l.title} onClick={()=>{if(confirm('Delete the lesson '+l.title+'?'))void mutate(async()=>{await request('lessons/'+encodeURIComponent(l.id),'DELETE');return 'Lesson deleted.'})}}>Delete</button>
      </div></li>)}</ul>
    <form onSubmit={e=>{e.preventDefault();void mutate(async()=>{
      await request(editing?'lessons/'+encodeURIComponent(editing):'lessons',editing?'PUT':'POST',{...draft,profile:classroom})
      setDraft({profile:'',title:'',steps:[]});setEditing(undefined);return 'Lesson saved.'
    })}}>
      <h3>{editing?'Edit lesson':'New lesson'}</h3>
      <label>Classroom profile<select value={classroom} onChange={e=>setDraft({...draft,profile:e.target.value,steps:[]})}>{profiles.map(p=><option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
      <label>Lesson title<input required maxLength={80} value={draft.title} onChange={e=>setDraft({...draft,title:e.target.value})}/></label>
      <ol aria-label="Lesson steps">{draft.steps.map((step,i)=><li key={i}>{label(step)}
        <div className="actions">
          <button type="button" disabled={i===0} aria-label={'Move step '+(i+1)+' up'} onClick={()=>move(i,-1)}>↑</button>
          <button type="button" disabled={i===draft.steps.length-1} aria-label={'Move step '+(i+1)+' down'} onClick={()=>move(i,1)}>↓</button>
          <button type="button" aria-label={'Remove step '+(i+1)} onClick={()=>setDraft({...draft,steps:draft.steps.filter((_,j)=>j!==i)})}>Remove</button>
        </div></li>)}</ol>
      {!draft.steps.length&&<p>Add at least one video or fact.</p>}
      <label>Add an approved video<select value="" disabled={draft.steps.length>=40} onChange={e=>{if(e.target.value)add({kind:'video',id:e.target.value})}}>
        <option value="">{approved.length?'Choose a video':'No videos are approved for this classroom yet'}</option>
        {approved.map(m=><option key={m.id} value={m.id}>{m.title}</option>)}
      </select></label>
      <label>Find a fact to add<input type="search" value={factSearch} onChange={e=>setFactSearch(e.target.value)}/></label>
      {factChoices.length>0&&<ul>{factChoices.map(f=><li key={f.id}>{f.text} <button type="button" disabled={draft.steps.length>=40} aria-label={'Add fact: '+f.text} onClick={()=>add({kind:'fact',id:f.id})}>Add</button></li>)}</ul>}
      <div><button disabled={busy||!draft.steps.length}>{editing?'Save lesson':'Add lesson'}</button>{editing&&<button type="button" onClick={()=>{setEditing(undefined);setDraft({profile:'',title:'',steps:[]})}}>Cancel</button>}</div>
    </form>
    {notice&&<p role="status" className="notice">{notice}</p>}
    {error&&<p role="alert">{error}</p>}
  </section>
}
