import {useEffect,useRef,useState} from 'react'
import {request} from './api'

type Props={startPlaying:boolean;id:string;duration:number;captions:boolean;enableCaptions:boolean;resume:number;finished:()=>void;position:(seconds:number)=>void}
export function WatchPlayer({startPlaying,id,duration,captions,enableCaptions,resume,finished,position}:Props){
  const [attempt,setAttempt]=useState(0)
  const [failed,setFailed]=useState(false)
  const [ready,setReady]=useState(false)
  const initial=useRef(resume)
  const latest=useRef(resume)
  const lastSent=useRef(0)
  const [saveError,setSaveError]=useState(false)
  const [paused,setPaused]=useState(!startPlaying)
  const video=useRef<HTMLVideoElement>(null)
  // Montessori is about time: a child may pause, but never skip, rewind or change speed.
  // The furthest point reached is the only place the video may be.
  const allowed=useRef(resume)
  useEffect(()=>{
    const session=navigator.mediaSession
    if(!session)return
    const actions:MediaSessionAction[]=['seekbackward','seekforward','seekto','previoustrack','nexttrack']
    for(const action of actions){try{session.setActionHandler(action,()=>{/* Skipping is off. */})}catch{/* Not every browser knows every action. */}}
    return ()=>{for(const action of actions){try{session.setActionHandler(action,null)}catch{/* Ignore. */}}}
  },[])
  function toggle(){
    const v=video.current
    if(!v)return
    if(v.paused)void v.play().catch(()=>{/* The browser may need another tap. */})
    else v.pause()
  }
  const base='/api/watch/media/'+encodeURIComponent(id)
  function progress(v:HTMLVideoElement,immediate:boolean){
    if(!v.readyState||v.ended||failed)return
    const seconds=Math.min(duration,v.currentTime)
    if(!v.seeking&&seconds>allowed.current&&seconds-allowed.current<5)allowed.current=seconds
    latest.current=seconds;position(seconds)
    if(seconds<=0 || (!immediate&&Date.now()-lastSent.current<10000))return
    lastSent.current=Date.now()
    void request('watch/bookmark','POST',{id,kind:'position',position:seconds}).then(()=>setSaveError(false)).catch(()=>setSaveError(true))
  }
  function fallback(){
    if(attempt>=2){setFailed(true);return}
    initial.current=latest.current;allowed.current=latest.current;setReady(false);setAttempt(attempt+1)
  }
  return <>
    {attempt>0&&!ready&&!failed&&<p role="status">Preparing compatible playback…</p>}
    {failed?<p role="alert">This video could not be played. <button onClick={()=>{setFailed(false);setReady(false);setAttempt(0)}}>Try again</button></p>:
      <div className={'pause-only'+(paused?' is-paused':'')}>
        <video ref={video} key={attempt} playsInline preload="metadata" autoPlay={startPlaying} disablePictureInPicture disableRemotePlayback controlsList="nodownload noplaybackrate noremoteplayback"
          src={base+(attempt===0?'/file':attempt===1?'/compatible':'/compatible?encode=1')}
          onClick={toggle}
          onLoadedMetadata={e=>{const v=e.currentTarget;const start=initial.current;if(start>0&&start<v.duration){allowed.current=start;v.currentTime=start}setReady(true)}}
          onSeeking={e=>{const v=e.currentTarget;if(Math.abs(v.currentTime-allowed.current)>1.5)v.currentTime=allowed.current}}
          onRateChange={e=>{if(e.currentTarget.playbackRate!==1)e.currentTarget.playbackRate=1}}
          onPlay={()=>setPaused(false)}
          onTimeUpdate={e=>progress(e.currentTarget,false)} onPause={e=>{setPaused(true);progress(e.currentTarget,true)}}
          onEnded={finished} onError={fallback}>
          {captions&&<track kind="captions" label="Captions" default={enableCaptions} src={base+'/captions'}/>}
        </video>
        <button type="button" className="pause-button" data-choice aria-label={paused?'Play':'Pause'} onClick={toggle}>{paused?'▶':'❚❚'}</button>
      </div>}
    {saveError&&<p role="status">Playback position could not be saved.</p>}
  </>
}
