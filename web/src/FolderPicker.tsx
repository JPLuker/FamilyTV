import {useCallback,useEffect,useState} from 'react'
import {errorMessage,request} from './api'
import type {Place} from './LibraryFolder'

type Browse={place:string;path:string;folders:{name:string;videos:number;more?:boolean}[];here:number;videos:number;more?:boolean}
export type Pick={place:string;path:string;videos:number;more:boolean}

const placeIcons:Record<string,string>={Videos:'🎬',Movies:'🎞️',Downloads:'⬇️',Desktop:'🖥️','Your user folder':'🏠'}
export const placeIcon=(p:Place)=>p.kind==='drive'?'💽':placeIcons[p.name]||'📁'

// A drive's size in the units its box says.
export function driveSize(bytes?:number){
  if(!bytes)return ''
  const tb=bytes/1e12
  return tb>=1?`${tb.toFixed(tb>=10?0:1)} TB drive`:`${Math.max(1,Math.round(bytes/1e9))} GB drive`
}

export function videoCount(n:number,more?:boolean){
  if(!n&&!more)return 'No videos'
  return `${n}${more?'+':''} ${n===1&&!more?'video':'videos'}`
}

// The name a parent knows a folder by: the place's name, then the folders inside it.
export function folderLabel(places:Place[]|null|undefined,place:string,path:string){
  const top=places?.find(p=>p.path===place)?.name||(place?place.split(/[\\/]/).filter(Boolean).pop()||place:'Shared media')
  return path==='.'?top:[top,...path.split('/')].join(' / ')
}

// Picks the folder with the family's videos. Places on this computer are on
// the left (on top on a phone), the folders inside on the right, each with how
// many videos it holds, so the right folder stands out before it's chosen.
// Looking around changes nothing; the page using this saves the pick.
export default function FolderPicker({places,startPlace,startPath,onPick}:{
  places:Place[]|null;startPlace:string;startPath:string;onPick:(pick:Pick|undefined)=>void
}){
  const [place,setPlace]=useState(startPlace||places?.[0]?.path||'')
  const [shown,setShown]=useState<Browse>()
  const [loading,setLoading]=useState(true)
  const [error,setError]=useState('')
  const open=useCallback(async(where:string,path:string)=>{
    setLoading(true);setError('')
    try{
      const result=await request<Browse>('media/browse?'+new URLSearchParams({place:where,path}))
      setPlace(result.place);setShown(result)
    }catch(e){setError(errorMessage(e))}finally{setLoading(false)}
  },[])
  useEffect(()=>{void open(startPlace||places?.[0]?.path||'',startPath||'.')},[open,startPlace,startPath,places])
  useEffect(()=>{onPick(shown&&!loading?{place:shown.place,path:shown.path,videos:shown.videos,more:Boolean(shown.more)}:undefined)},[shown,loading,onPick])

  const crumbs=shown&&shown.path!=='.'?shown.path.split('/'):[]
  const top=folderLabel(places,place,'.')
  return <div className={'picker'+(places?.length?'':' no-places')}>
    {places&&places.length>0&&<nav className="picker-places" aria-label="Places on this computer">
      <p className="picker-label">Places</p>
      <ul>{places.map(p=><li key={p.path}>
        <button type="button" aria-current={p.path===place?'true':undefined} disabled={loading&&p.path===place} onClick={()=>void open(p.path,'.')} title={p.path}>
          <span className="picker-icon" aria-hidden="true">{placeIcon(p)}</span>
          <span className="picker-name"><strong>{p.name}</strong>{p.kind==='drive'&&<small>{driveSize(p.size)||'Drive'}</small>}</span>
        </button>
      </li>)}</ul>
    </nav>}
    <div className="picker-main">
      <nav className="picker-crumbs" aria-label="Folder you’re looking in">
        <ol>
          <li><button type="button" className="link" disabled={loading||crumbs.length===0} onClick={()=>void open(place,'.')}>{top}</button></li>
          {crumbs.map((name,i)=><li key={i}>{i===crumbs.length-1?<span aria-current="location">{name}</span>:
            <button type="button" className="link" disabled={loading} onClick={()=>void open(place,crumbs.slice(0,i+1).join('/'))}>{name}</button>}</li>)}
        </ol>
      </nav>
      {shown&&<p className={'picker-here'+(shown.videos?' has':'')} aria-live="polite">
        <span aria-hidden="true">{shown.videos?'🎬':'📂'}</span>
        <span>{shown.videos?<>This folder has <strong>{videoCount(shown.videos,shown.more)}</strong>{shown.here!==shown.videos?' in it and its folders':''}.</>:'No videos in this folder yet.'}</span>
      </p>}
      {error&&<p role="alert">{error}</p>}
      {loading&&!shown?<p role="status">Looking…</p>:shown&&<ul className="picker-list" aria-busy={loading}>
        {crumbs.length>0&&<li><button type="button" className="picker-up" disabled={loading} onClick={()=>void open(place,crumbs.slice(0,-1).join('/')||'.')}>
          <span className="picker-icon" aria-hidden="true">↩</span><span className="picker-name"><strong>Up one folder</strong></span></button></li>}
        {shown.folders.map(f=><li key={f.name}><button type="button" className={f.videos?'':'empty'} disabled={loading} onClick={()=>void open(place,shown.path==='.'?f.name:shown.path+'/'+f.name)}>
          <span className="picker-icon" aria-hidden="true">📁</span>
          <span className="picker-name"><strong>{f.name}</strong></span>
          <span className="picker-count">{videoCount(f.videos,f.more)}</span>
          <span className="picker-go" aria-hidden="true">›</span>
        </button></li>)}
        {!shown.folders.length&&<li className="picker-none">No folders inside this one.</li>}
      </ul>}
    </div>
  </div>
}
