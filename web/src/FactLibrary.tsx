import FactPictureForm,{type PictureInfo} from './FactPicture'
import {useEffect,useState} from 'react'
import {ApiError,errorMessage,request} from './api'

export type Quiz={question?:string;answer?:string;wrong?:string[];false?:string}
export type Fact={id:string;text:string;subject:string;grade_min:number;grade_max:number;source:string;url?:string;custom?:boolean;hidden?:boolean;quiz?:Quiz;picture?:PictureInfo}
export const grades=['K','1','2','3','4','5','6','7','8','9','10','11','12']
// A child's grade can also be younger than Kindergarten. The fact library
// starts at Kindergarten, so younger children get those facts.
export const childGrades=['T','PS','PK',...grades]
const youngGrades:Record<string,string>={T:'Toddler (ages 1–2)',PS:'Preschool (age 3)',PK:'Pre-K (age 4)',K:'Kindergarten'}
export const gradeName=(g:string)=>youngGrades[g]||'Grade '+g
export const gradeLabel=(min:number,max:number)=>min===0&&max===12?'All grades':`Grades ${grades[min]}–${grades[max]}`
const blank={text:'',subject:'',grade_min:0,grade_max:12,source:'',url:'',question:'',answer:'',wrong:'',false:''}
const pageSize=25

export default function FactLibrary({onExpired,onChanged,home=false}:{onExpired:()=>void;onChanged:()=>void;home?:boolean}){
  const [facts,setFacts]=useState<Fact[]>([])
  const [subjects,setSubjects]=useState<string[]>([])
  const [subject,setSubject]=useState('')
  const [search,setSearch]=useState('')
  const [shown,setShown]=useState(pageSize)
  const [draft,setDraft]=useState(blank)
  const [editing,setEditing]=useState<string>()
  const [picturing,setPicturing]=useState<string>()
  const [withPictures,setWithPictures]=useState(false)
  const [busy,setBusy]=useState(false)
  const [notice,setNotice]=useState('')
  const [error,setError]=useState('')
  const [reload,setReload]=useState(0)
  useEffect(()=>{
    let active=true
    request<{facts:Fact[];subjects:string[]}>('facts').then(result=>{if(active){setFacts(result.facts);setSubjects(result.subjects)}})
      .catch(e=>{if(!active)return;if(e instanceof ApiError&&e.status===401)onExpired();else setError(errorMessage(e))})
    return ()=>{active=false}
  },[reload,onExpired])
  async function mutate(work:()=>Promise<string>){
    setBusy(true);setError('');setNotice('')
    try{setNotice(await work());setReload(n=>n+1);onChanged()}
    catch(e){if(e instanceof ApiError&&e.status===401)onExpired();else setError(errorMessage(e))}
    finally{setBusy(false)}
  }
  const term=search.trim().toLowerCase()
  const matching=facts.filter(f=>(!subject||f.subject===subject)&&(!withPictures||f.picture)&&(!term||(f.text+' '+f.source).toLowerCase().includes(term)))
  return <section aria-labelledby="facts-heading">
    <h2 id="facts-heading">Fun facts</h2>
    <p>Facts appear at the end of a session{home?'':' and in Classroom Mode'}. Each one needs a source. Hidden facts never reach a screen.</p>
    <details><summary>Browse, add and import facts</summary>
    <div className="actions">
      <label>Filter by subject<select value={subject} onChange={e=>{setSubject(e.target.value);setShown(pageSize)}}><option value="">All subjects</option>{subjects.map(s=><option key={s}>{s}</option>)}</select></label>
      <label>Search facts<input type="search" value={search} onChange={e=>{setSearch(e.target.value);setShown(pageSize)}}/></label>
      <label className="toggle"><input type="checkbox" checked={withPictures} onChange={e=>{setWithPictures(e.target.checked);setShown(pageSize)}}/> Only facts with pictures</label>
    </div>
    <p className="hint">{facts.filter(f=>f.picture).length} facts have pictures. Picture Detective and Memory Match need pictures of at least three different things.</p>
    <p>{matching.length} of {facts.length} facts</p>
    <ul className="fact-list">{matching.slice(0,shown).map(f=><li key={f.id} className={f.hidden?'hidden-fact':undefined}>
      <p>{f.text}</p>
      {f.picture&&<figure className="fact-picture"><img src={'/api/facts/'+encodeURIComponent(f.id)+'/picture?v='+f.picture.version} alt={f.picture.shows} width={96} loading="lazy"/><figcaption>{f.picture.shows} · {f.picture.credit} · {f.picture.license}</figcaption></figure>}
      <small>{f.subject} · {gradeLabel(f.grade_min,f.grade_max)} · {f.url?<a href={f.url} rel="noreferrer" target="_blank">{f.source}</a>:f.source}{f.hidden?' · Hidden':''}</small>
      <div className="actions">
        <button disabled={busy} aria-label={(f.hidden?'Show ':'Hide ')+'fact: '+f.text} onClick={()=>mutate(async()=>{await request('facts/'+encodeURIComponent(f.id)+'/visibility','PUT',{hidden:!f.hidden});return f.hidden?'Fact shown.':'Fact hidden.'})}>{f.hidden?'Show':'Hide'}</button>
        <button disabled={busy} aria-label={(f.picture?'Change picture for fact: ':'Add picture to fact: ')+f.text} onClick={()=>setPicturing(picturing===f.id?undefined:f.id)}>{f.picture?'Change picture':'Add picture'}</button>
        {f.custom&&<>
          <button disabled={busy} aria-label={'Edit fact: '+f.text} onClick={()=>{setEditing(f.id);setDraft({text:f.text,subject:f.subject,grade_min:f.grade_min,grade_max:f.grade_max,source:f.source,url:f.url||'',question:f.quiz?.question||'',answer:f.quiz?.answer||'',wrong:(f.quiz?.wrong||[]).join('\n'),false:f.quiz?.false||''})}}>Edit</button>
          <button disabled={busy} aria-label={'Delete fact: '+f.text} onClick={()=>{if(confirm('Delete this fact? It also leaves any lesson that uses it.'))void mutate(async()=>{await request('facts/'+encodeURIComponent(f.id),'DELETE');return 'Fact deleted.'})}}>Delete</button>
        </>}
      </div>
      {picturing===f.id&&<FactPictureForm factId={f.id} factText={f.text} picture={f.picture} cancel={()=>setPicturing(undefined)} done={message=>{setPicturing(undefined);setNotice(message);setReload(n=>n+1);onChanged()}}/>}
    </li>)}</ul>
    {matching.length>shown&&<button onClick={()=>setShown(n=>n+pageSize)}>Show more facts</button>}
    <form onSubmit={e=>{e.preventDefault();void mutate(async()=>{
      await request(editing?'facts/'+encodeURIComponent(editing):'facts',editing?'PUT':'POST',factBody(draft))
      setDraft(blank);setEditing(undefined);return editing?'Fact saved.':'Fact added.'
    })}}>
      <h3>{editing?'Edit fact':'Add a fact'}</h3>
      <label>Fact<textarea required maxLength={280} rows={2} value={draft.text} onChange={e=>setDraft({...draft,text:e.target.value})}/></label>
      <label>Fact subject<input required maxLength={40} list="fact-subjects" value={draft.subject} onChange={e=>setDraft({...draft,subject:e.target.value})}/></label>
      <datalist id="fact-subjects">{subjects.map(s=><option key={s} value={s}/>)}</datalist>
      <div className="actions">
        <label>From grade<select value={draft.grade_min} onChange={e=>setDraft({...draft,grade_min:Number(e.target.value)})}>{grades.map((g,i)=><option key={g} value={i}>{g}</option>)}</select></label>
        <label>To grade<select value={draft.grade_max} onChange={e=>setDraft({...draft,grade_max:Number(e.target.value)})}>{grades.map((g,i)=><option key={g} value={i}>{g}</option>)}</select></label>
      </div>
      <label>Fact source<input required maxLength={120} value={draft.source} onChange={e=>setDraft({...draft,source:e.target.value})}/></label>
      <label>Source link (optional)<input type="url" maxLength={500} placeholder="https://" value={draft.url} onChange={e=>setDraft({...draft,url:e.target.value})}/></label>
      <details><summary>Game questions (optional)</summary>
        <p className="hint">Games use these if you fill them in. Check each answer against the source.</p>
        <label>Quiz question<input maxLength={160} value={draft.question} onChange={e=>setDraft({...draft,question:e.target.value})}/></label>
        <label>Right answer<input maxLength={60} required={Boolean(draft.question.trim())} value={draft.answer} onChange={e=>setDraft({...draft,answer:e.target.value})}/></label>
        <label>Wrong answers (one per line, up to 3)<textarea rows={3} required={Boolean(draft.question.trim())} value={draft.wrong} onChange={e=>setDraft({...draft,wrong:e.target.value})}/></label>
        <label>A false version of the fact, for true or false<textarea maxLength={280} rows={2} value={draft.false} onChange={e=>setDraft({...draft,false:e.target.value})}/></label>
      </details>
      <div><button disabled={busy}>{editing?'Save fact':'Add fact'}</button>{editing&&<button type="button" onClick={()=>{setEditing(undefined);setDraft(blank)}}>Cancel</button>}</div>
    </form>
    <details><summary>Import or export facts</summary>
      <p>Import a JSON file of facts. Each fact needs text, a subject and a source. Grades are optional (0 is K). Facts already in the library are skipped.</p>
      <label>Fact file<input type="file" accept="application/json,.json" disabled={busy} onChange={e=>{
        const file=e.target.files?.[0];e.target.value=''
        if(file)void mutate(async()=>{
          const response=await fetch('/api/facts/import',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:await file.text()})
          const result=await response.json().catch(()=>({}))
          if(!response.ok)throw new ApiError(response.status,result.error||'Montessori could not import the file.')
          const first=result.problems?.[0]
          return `Added ${result.added} facts. ${result.duplicates} were already in the library. ${result.rejected} were rejected${first?` (row ${first.row}: ${first.error})`:''}.`
        })
      }}/></label>
      <a href="/api/facts/export" download>Export the facts you added</a>
    </details>
    </details>
    {notice&&<p role="status" className="notice">{notice}</p>}
    {error&&<p role="alert">{error}</p>}
  </section>
}

function factBody(d:typeof blank){
  const {question,answer,wrong,false:untrue,...rest}=d
  const quiz={question:question.trim(),answer:answer.trim(),wrong:wrong.split('\n').map(w=>w.trim()).filter(Boolean),false:untrue.trim()}
  return {...rest,text:rest.text.trim(),quiz:quiz.question||quiz.false?quiz:undefined}
}
