import {useState} from 'react'
import {ApiError} from './api'

export type PictureInfo={shows:string;credit:string;license:string;source?:string;version:string}
export const licenses:[string,string][]=[['own','Our own picture'],['public-domain','Public domain'],['cc0','CC0'],['cc-by','CC BY'],['cc-by-sa','CC BY-SA'],['permission','Used with permission'],['unsplash','Unsplash License']]

// A parent adds a real photo or drawing to a fact, with who made it and its license.
export default function FactPictureForm({factId,factText,picture,done,cancel}:{factId:string;factText:string;picture?:PictureInfo;done:(message:string)=>void;cancel:()=>void}){
  const [shows,setShows]=useState(picture?.shows||'')
  const [credit,setCredit]=useState(picture?.credit||'')
  const [license,setLicense]=useState(licenses.find(([,name])=>name===picture?.license)?.[0]||'')
  const [source,setSource]=useState(picture?.source||'')
  const [file,setFile]=useState<File>()
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const path='/api/facts/'+encodeURIComponent(factId)+'/picture'
  async function send(method:'PUT'|'DELETE'){
    setBusy(true);setError('')
    try{
      let body:FormData|undefined
      if(method==='PUT'){
        body=new FormData()
        if(file)body.append('picture',file)
        body.append('shows',shows);body.append('credit',credit);body.append('license',license);body.append('source',source)
      }
      const response=await fetch(path,{method,body,credentials:'same-origin'})
      if(!response.ok){const r=await response.json().catch(()=>({}));throw new ApiError(response.status,r.error||'Montessori could not save the picture.')}
      done(method==='PUT'?'Picture saved.':'Picture removed.')
    }catch(e){setError(e instanceof Error?e.message:'Could not reach Montessori.')}
    finally{setBusy(false)}
  }
  return <form className="fact-picture-form" aria-label={'Picture for fact: '+factText} onSubmit={e=>{e.preventDefault();void send('PUT')}}>
    {picture&&<img src={path+'?v='+picture.version} alt={picture.shows} width={160}/>}
    <p className="hint">Use a real photo or drawing you're allowed to use, like your own, a public domain picture from NASA or the Library of Congress, a free Unsplash photo (not Unsplash+), or one with a Creative Commons license. No AI-made pictures.</p>
    <label>{picture?'Replace the picture (optional)':'Picture (JPEG or PNG, up to 3 MB)'}<input type="file" accept="image/jpeg,image/png" required={!picture} onChange={e=>setFile(e.target.files?.[0])}/></label>
    <label>What it shows<input required maxLength={40} placeholder="Saturn" value={shows} onChange={e=>setShows(e.target.value)}/></label>
    <label>Who took or made it<input required maxLength={120} placeholder="NASA/JPL" value={credit} onChange={e=>setCredit(e.target.value)}/></label>
    <label>License<select required value={license} onChange={e=>setLicense(e.target.value)}><option value="">Choose…</option>{licenses.map(([id,name])=><option key={id} value={id}>{name}</option>)}</select></label>
    <label>Where it came from (optional link)<input type="url" maxLength={500} placeholder="https://" value={source} onChange={e=>setSource(e.target.value)}/></label>
    {error&&<p role="alert">{error}</p>}
    <div className="actions">
      <button disabled={busy}>Save picture</button>
      {picture&&<button type="button" disabled={busy} onClick={()=>void send('DELETE')}>Remove picture</button>}
      <button type="button" onClick={cancel}>Cancel</button>
    </div>
  </form>
}
