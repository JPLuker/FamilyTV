import Brand from './Brand'
import {TopicBadge} from './TopicBadge'
import {useCallback,useEffect,useRef,useState} from 'react'
import {WatchPlayer} from './WatchPlayer'
import type {Discovery} from './DiscoverySettings'
import {ApiError,errorMessage,request} from './api'
type Item={id:string;title:string;subject:string;duration_seconds:number;captions:boolean}
import {avatars} from './avatars'
type Step={kind:'video';video:Item}|{kind:'fact';fact:Fact}
type Lesson={id:string;title:string;steps:Step[]}
type Catalog={arcade?:ArcadeMenu|null;game?:{id:string;format:string}|null;kind?:string;ending_facts?:Fact[];facts?:Fact[];lessons?:Lesson[];rotation:string;ending_topic:string;quiet_ending:boolean;resume:number;avatar?:string;discovery:Discovery;large_text:boolean;high_contrast:boolean;ending_music:boolean;items:Item[];current:Item|null;deadline:number;server_time:number;captions:boolean;navigation:string;reduced_motion:boolean}
import {chooseFact,factPicture,type Fact} from './endingFacts'
import FactImage from './FactImage'
import Arcade,{type ArcadeMenu} from './Arcade'
import ArtPlaceholder from './ArtPlaceholder'
import InstallHint from './InstallHint'
const nativePlayer=navigator.userAgent.includes('Montessori-AndroidTV')
const nativeTV=nativePlayer && !navigator.userAgent.includes('Montessori-Handheld')
const joinCode=location.pathname==='/watch'?location.hash.slice(1):''
if(joinCode)history.replaceState(null,'','/watch')
let joining:Promise<unknown>|undefined
// After a session ends here, the screen keeps saying goodnight for an hour, even
// if the page is reloaded, so the ending never turns into a way to start again.
const endedKey='montessori-ended-at'
const endedRecently=()=>Date.now()-Number(localStorage.getItem(endedKey)||0)<60*60*1000
// A stable order within a session keeps polling and remote focus predictable.
function subjectOrder(seed:string, name:string){
  let hash=2166136261
  for(const char of name.toLowerCase()+'|'+seed)hash=Math.imul(hash^char.charCodeAt(0),16777619)
  return hash>>>0
}
export default function Viewer(){
  const [catalog,setCatalog]=useState<Catalog>()
  const [error,setError]=useState('')
  const hasViewed=useRef(false)
  const [screen,setScreen]=useState('')
  const [allowStart,setAllowStart]=useState(false)
  const [children,setChildren]=useState<{id:string;name:string;avatar?:string}[]>([])
  const [who,setWho]=useState('')
  const [pin,setPin]=useState('')
  const [credential,setCredential]=useState<'pin'|'password'>('pin')
  const [length,setLength]=useState('one')
  const [waiting,setWaiting]=useState(false)
  const [ended,setEnded]=useState(false)
  const preferences=useRef<{ending_facts?:Fact[];ending_topic:string;quiet_ending:boolean;large_text:boolean;high_contrast:boolean;reduced_motion:boolean;ending_music:boolean}>({ending_topic:"",quiet_ending:true,large_text:false,high_contrast:false,reduced_motion:false,ending_music:false})
  const strip=useRef<HTMLDivElement>(null)
  const [edges,setEdges]=useState({back:false,next:false})
  const root=useRef<HTMLElement>(null)
  const explicitPlay=useRef('')
  const lastTile=useRef('')
  const position=useRef<number|undefined>(undefined)
  const [busy,setBusy]=useState(false)
  const [fact,setFact]=useState<Fact>()
  const [presenting,setPresenting]=useState<{title:string;steps:Step[];index:number}>()
  const [game,setGame]=useState('')
  // A parent sends a game from the portal; the child never picks one. Each send has its own id, shown once.
  const shownGame=useRef('')
  const sentGame=useRef('')
  const localDeadline=useRef(0)
  const [hardStop,setHardStop]=useState(false)
  const [showSignOff,setShowSignOff]=useState(true)
  const [music,setMusic]=useState('')
  useEffect(()=>{
    if(!ended)return
    let cancelled=false
    let timer:ReturnType<typeof setTimeout>
    async function check(){
      try{
        const state=await request<{paired:boolean;active:boolean;screen?:string;allow_start?:boolean;credential?:string;profile?:string;profiles?:{id:string;name:string;avatar?:string}[]}>('watch/device')
        if(cancelled)return
        setAllowStart(Boolean(state.allow_start));setScreen(state.screen||'');setCredential(state.credential==='password'?'password':'pin')
        const choices=state.profiles||[]
        setChildren(choices)
        setWho(old=>choices.some(c=>c.id===old)?old:(state.profile&&choices.some(c=>c.id===state.profile)?state.profile:choices[0]?.id||''))
        setWaiting(state.paired&&!hasViewed.current&&!endedRecently())
        if(state.active){localStorage.removeItem(endedKey);setEnded(false);setWaiting(false);setShowSignOff(true);setHardStop(false);return}
        if(!state.paired)return
      }catch{ /* Retry when the household server is reachable again. */ }
      if(!cancelled)timer=setTimeout(check,2000)
    }
    void check()
    return()=>{cancelled=true;clearTimeout(timer)}
  },[ended])
  const musicEnabled=Boolean((catalog||preferences.current).ending_music)
  useEffect(()=>{
    if(!musicEnabled){setMusic('');return}
    let active=true,url=''
    const controller=new AbortController()
    fetch('/api/watch/ending-music',{credentials:'same-origin',signal:controller.signal}).then(async response=>{
      if(!active||!response.ok)return
      const blob=await response.blob()
      if(active){url=URL.createObjectURL(blob);setMusic(url)}
    }).catch(()=>{/* Ending music is optional. The visual ending remains available. */})
    return()=>{active=false;controller.abort();if(url)URL.revokeObjectURL(url)}
  },[musicEnabled])
  const revision=useRef(0)
  const mounted=useRef(true)
  const end=useCallback(()=>{if(hasViewed.current)localStorage.setItem(endedKey,String(Date.now()));if(localDeadline.current && performance.now()>=localDeadline.current)setHardStop(true);revision.current++;setCatalog(undefined);setEnded(true);setError('')},[])
  const refresh=useCallback(async()=>{
    const n=++revision.current
    const sent=performance.now()
    try{
      const next=await request<Catalog>('watch')
      if(mounted.current&&n===revision.current){next.server_time+=Math.ceil(performance.now()-sent);localDeadline.current=next.deadline?performance.now()+next.deadline-next.server_time:0;preferences.current=next;hasViewed.current=true;setCatalog(next);setError('')}
    }catch(e){
      if(mounted.current&&n===revision.current){
        if(e instanceof ApiError && e.status===403)end()
        else{setCatalog(undefined);setError('Connection lost. Waiting for Montessori…')}
      }
    }
  },[end])
  useEffect(()=>{
    mounted.current=true
    if(ended)return
    let cancelled=false
    let timer:ReturnType<typeof setTimeout>
    async function connect(){
      try {
        if(joinCode){joining??=request('watch/join','POST',{code:joinCode});await joining}
        if(!cancelled)await refresh()
      }catch(e){if(!cancelled){setError(errorMessage(e));setCatalog(undefined)}}
      finally{if(!cancelled)timer=setTimeout(connect,1500)}
    }
    void connect()
    function disconnected(){revision.current++;setCatalog(undefined);setError('Connection lost. Waiting for Montessori…')}
    window.addEventListener('offline',disconnected)
    return()=>{cancelled=true;mounted.current=false;clearTimeout(timer);window.removeEventListener('offline',disconnected)}
  },[ended,refresh])
  useEffect(()=>{
    if(!catalog?.deadline || catalog.deadline-catalog.server_time>2147483647)return
    const timeout=setTimeout(()=>{setHardStop(true);end()},Math.min(2147483647,Math.max(0,catalog.deadline-catalog.server_time)))
    return()=>clearTimeout(timeout)
  },[catalog,end])
  useEffect(()=>{
    const sent=catalog?.game
    if(!sent||catalog?.current||sent.id===shownGame.current||!catalog?.arcade?.formats.some(f=>f.id===sent.format))return
    shownGame.current=sent.id;sentGame.current=sent.id;setPresenting(undefined);setGame(sent.format)
  },[catalog])
  function closeGame(){
    setGame('')
    const id=sentGame.current;sentGame.current=''
    if(id)void request('watch/arcade/done','POST',{id}).catch(()=>{})
  }
  useEffect(()=>{
    if(!ended)return
    setGame('')
    if(!preferences.current.quiet_ending&&!hardStop)setFact(chooseFact(preferences.current.ending_facts||[]))
    const timer=setTimeout(()=>setShowSignOff(false),12000)
    return ()=>clearTimeout(timer)
  },[ended])
  async function action(action:'play'|'finish'|'leave',id:string){
    setBusy(true);setError('')
    try{
      if(action==='play')lastTile.current=id
      const result=await request<{ended?:boolean}>('watch/'+action,'POST',{id,position:action==='leave'?position.current:undefined})
      if(action==='play'){
        explicitPlay.current=id
        if(nativePlayer){location.assign('/watch/native')}
      }else{explicitPlay.current=''}
      if(result.ended)end();else await refresh()
    }catch(e){if(e instanceof ApiError&&e.status===403)end();else setError(errorMessage(e))}finally{setBusy(false)}
  }
  function move(e:React.KeyboardEvent<HTMLElement>){
    if(e.key==='Escape'||e.key==='BrowserBack'){if(goBack())e.preventDefault();return}
    if(!['ArrowLeft','ArrowRight','ArrowUp','ArrowDown'].includes(e.key))return
    const target=e.target as HTMLElement
    if(target.tagName==='VIDEO'||(target.tagName==='INPUT'&&['ArrowLeft','ArrowRight'].includes(e.key)))return
    const card=target.closest('.picture-wall li')
    if(card){
      const sibling=e.key==='ArrowDown'&&target.hasAttribute('data-choice')?card.querySelector('summary'):
        e.key==='ArrowUp'&&target.tagName==='SUMMARY'?card.querySelector<HTMLElement>('[data-choice]'):null
      if(sibling){e.preventDefault();sibling.focus();return}
    }
    const controls=Array.from(e.currentTarget.querySelectorAll<HTMLElement>('button:not(:disabled),a[href],input,video,summary')).filter(el=>el.getClientRects().length)
    const box=target.getBoundingClientRect()
    const horizontal=e.key==='ArrowLeft'||e.key==='ArrowRight', sign=e.key==='ArrowLeft'||e.key==='ArrowUp'?-1:1
    const candidates=controls.filter(el=>el!==target).map(el=>{
      const r=el.getBoundingClientRect()
      const dx=r.left+r.width/2-box.left-box.width/2,dy=r.top+r.height/2-box.top-box.height/2
      return {el,forward:(horizontal?dx:dy)*sign,side:Math.abs(horizontal?dy:dx)}
    }).filter(c=>c.forward>2).sort((a,b)=>(a.forward+4*a.side)-(b.forward+4*b.side))
    e.preventDefault();candidates[0]?.el.focus()
  }
  const current=catalog?.current
  const visible=catalog?.items||[]
  const groups=new Map<string,{label:string;items:Item[]}>()
  for(const item of visible){
    const label=item.subject.trim(), key=label.toLowerCase()
    if(!groups.has(key))groups.set(key,{label:label||'More videos',items:[]})
    groups.get(key)!.items.push(item)
  }
  const rows=Array.from(groups.values()).sort((a,b)=>subjectOrder(catalog?.rotation||'',a.label)-subjectOrder(catalog?.rotation||'',b.label))
  const ordered=rows.flatMap(group=>group.items.map(item=>({label:group.label,item})))
  const split=Math.ceil(ordered.length/2)
  const lanes=[ordered.slice(0,split),ordered.slice(split)].filter(lane=>lane.length).map(lane=>{
    const groups:{label:string;items:Item[]}[]=[]
    for(const {label,item} of lane){
      if(groups[groups.length-1]?.label!==label)groups.push({label,items:[]})
      groups[groups.length-1].items.push(item)
    }
    return groups
  })
  const updateEdges=useCallback(()=>{
    const el=strip.current
    if(el)setEdges({back:el.scrollLeft>2,next:el.scrollLeft+el.clientWidth<el.scrollWidth-2})
  },[])
  const stripKey=ordered.map(entry=>entry.item.id).join(',')
  useEffect(()=>{
    const el=strip.current
    if(!el)return
    updateEdges()
    const observer=new ResizeObserver(updateEdges)
    observer.observe(el)
    return ()=>observer.disconnect()
  },[stripKey,current?.id,updateEdges])
  function turn(direction:number){
    const el=strip.current
    if(!el)return
    el.scrollBy({left:direction*el.clientWidth*.85,behavior:'instant'})
    updateEdges()
  }
  async function mark(m:Item){
    const control=document.activeElement as HTMLElement|null
    setBusy(true)
    try{await request('watch/bookmark','POST',{id:m.id,kind:'later',enabled:true});await refresh()}
    catch(e){setError(errorMessage(e))}finally{
      setBusy(false)
      requestAnimationFrame(()=>{
        if(control?.isConnected)control.focus()
        else root.current?.querySelector<HTMLElement>('[data-choice]')?.focus()
      })
    }
  }
  function goBack(){
    if(busy)return true
    if(presenting&&!current){setPresenting(undefined);return true}
    if(game&&!current){closeGame();return true}
    const detail=root.current?.querySelector<HTMLDetailsElement>('details[open]')
    if(detail){detail.open=false;detail.querySelector('summary')?.focus();return true}
    if(current){void action('leave',current?.id||'');return true}
    return false
  }
  useEffect(()=>{
    const back=(event:Event)=>{if(goBack())event.preventDefault()}
    const leavePlayer=()=>{const id=current?.id||explicitPlay.current;if(id)void action('leave',id);else void refresh()}
    window.addEventListener('montessori-player-back',leavePlayer)
    window.addEventListener('montessori-back',back)
    return ()=>{window.removeEventListener('montessori-back',back);window.removeEventListener('montessori-player-back',leavePlayer)}
  })
  const nested=Boolean(current)
  useEffect(()=>{
    if(nested && !history.state?.montessoriViewer)history.pushState({montessoriViewer:true},'',location.href)
    if(!nested && history.state?.montessoriViewer)history.back()
  },[nested])
  useEffect(()=>{
    function pop(){
      if(!nested)return
      if(goBack()&&!history.state?.montessoriViewer)history.pushState({montessoriViewer:true},'',location.href)
    }
    window.addEventListener('popstate',pop)
    return ()=>window.removeEventListener('popstate',pop)
  })
  useEffect(()=>{
    function unfocusedBack(event:KeyboardEvent){
      if(document.activeElement===document.body && ['Escape','BrowserBack'].includes(event.key)&&goBack())event.preventDefault()
    }
    window.addEventListener('keydown',unfocusedBack)
    return ()=>window.removeEventListener('keydown',unfocusedBack)
  })
  const hasCatalog=Boolean(catalog)
  const gameFormat=game?catalog?.arcade?.formats.find(f=>f.id===game):undefined
  const presenterStep=presenting?presenting.title+'|'+presenting.index:''
  useEffect(()=>{
    if(!presenterStep)return
    root.current?.querySelector<HTMLElement>('.presenter [data-choice],#presenter-next')?.focus({preventScroll:true})
  },[presenterStep])
  useEffect(()=>{
    position.current=undefined
    if(!hasCatalog)return
    const focus=(current?root.current?.querySelector<HTMLElement>('video,.play-native'):
      document.getElementById('choice-'+lastTile.current))||root.current?.querySelector<HTMLElement>('[data-choice]')||root.current?.querySelector<HTMLElement>('button:not(:disabled),input')
    focus?.focus({preventScroll:true})
    if(!current && lastTile.current)focus?.scrollIntoView({inline:'nearest',block:'nearest'})
  },[current?.id,hasCatalog])
  return <main data-input={nativeTV?"remote":undefined} ref={root} onFocus={e=>{if(catalog?.discovery.spoken_labels&&'speechSynthesis' in window){
    const text=(e.target as HTMLElement).getAttribute('aria-label')
    if(text){const voice=speechSynthesis.getVoices().find(v=>v.localService);if(voice){speechSynthesis.cancel();const utterance=new SpeechSynthesisUtterance(text);utterance.voice=voice;speechSynthesis.speak(utterance)}}
  }}} className={['viewer','child-world',current?'playing':'',catalog&&!current?'choosing':'',ended?'night':'',ended&&preferences.current.quiet_ending?'quiet':'',preferences.current.large_text?'large':'',preferences.current.high_contrast?'contrast':'',preferences.current.reduced_motion?'still':''].join(' ')} onKeyDown={move}>{!ended&&!current&&<header><Brand/>{catalog?.avatar&&<span role="img" aria-label={catalog.avatar+' profile avatar'}>{avatars[catalog.avatar]}</span>}</header>}
    {ended?<section className={'night-ending'+(waiting?' ready-screen':'')}>{waiting?<ArtPlaceholder spot="ready-screen" label="Ready art" className="moon"/>:<ArtPlaceholder spot="ending-night" label="Night art" className="moon"/>}<h1>{waiting?'Ready when you are':'Viewing time is over'}</h1>
    {/* Starting belongs before a session. After one ends, the screen only says goodnight. */}
    {waiting&&(allowStart?<form className="start-here" onSubmit={async e=>{
      e.preventDefault();setBusy(true);setError('')
      try{
        const minutes=length==='one'?undefined:Number(length)
        await request('watch/device/start','POST',{...(credential==='pin'?{pin}:{password:pin}),profile:who,mode:minutes?'duration':'one_video',...(minutes?{minutes}:{})})
        document.documentElement.requestFullscreen?.().catch(()=>{/* Full screen is a nicety. */})
        setEnded(false);setWaiting(false);setHardStop(false);setShowSignOff(true)
      }
      catch(err){setError(errorMessage(err))}finally{setPin('');setBusy(false)}
    }}>
      <p className="start-lede">A grown-up can start watching here.</p>
      {children.length>1&&<fieldset className="start-who"><legend>Who’s watching?</legend>{children.map(c=><label key={c.id} className="chip-toggle"><input type="radio" name="start-who" checked={who===c.id} onChange={()=>setWho(c.id)}/><span>{c.avatar&&<span aria-hidden="true">{avatars[c.avatar]} </span>}{c.name}</span></label>)}</fieldset>}
      <fieldset className="start-length"><legend>For how long?</legend>{([['one','One video'],['30','30 minutes'],['60','1 hour']] as const).map(([value,label])=><label key={value} className="chip-toggle"><input type="radio" name="start-length" checked={length===value} onChange={()=>setLength(value)}/><span>{label}</span></label>)}</fieldset>
      <label>{credential==='pin'?'Parent PIN':'Parent password'}{credential==='pin'?<input type="password" inputMode="numeric" autoComplete="off" pattern="[0-9]{6,12}" required value={pin} onChange={e=>setPin(e.target.value)}/>:<input type="password" autoComplete="current-password" required value={pin} onChange={e=>setPin(e.target.value)}/>}</label>
      <button className="primary" disabled={busy}>{busy?'Starting…':'Start watching'}</button>
    </form>:<p className="start-lede">Start watching from the Montessori dashboard on your phone or computer. To start right here instead, turn on starting for this screen under Screens.</p>)}
    {waiting&&<InstallHint/>}
    {error&&<p role="alert">{error}</p>}{screen&&<p className="screen-name">This screen: {screen}</p>}{!waiting&&showSignOff&&!hardStop&&!preferences.current.quiet_ending&&<><h2>Did you know?</h2>{fact&&<FactImage picture={factPicture(fact)}/>}<p>{fact?.text}</p>{fact&&<small>{fact.source}</small>}{music&&<audio controls autoPlay src={music} aria-label="Session-ending music"/>}</>}</section>:<>
      {error&&<p role="alert">{error}</p>}
      {!catalog&&!error&&<p role="status">Connecting…</p>}
      {catalog?.deadline&&Boolean(catalog.discovery.warn_minutes)&&catalog.deadline-catalog.server_time<=(catalog.discovery.warn_minutes||0)*60000?<p>Viewing time ends soon.</p>:null}
      {catalog && (current?<section className="playback-stage"><div className="player-toolbar">
        <button aria-label="Close player" disabled={busy} onClick={()=>action('leave',current.id)}>←</button><h1>{current.title}</h1></div>
        {nativePlayer?<a className="play-native" href="/watch/native">Resume playback</a>:<WatchPlayer key={current.id} id={current.id} duration={current.duration_seconds} captions={current.captions} enableCaptions={catalog.captions}
          resume={catalog.resume} startPlaying={explicitPlay.current===current.id}
          position={seconds=>{position.current=seconds}} finished={()=>void action('finish',current.id)}/>}
      </section>:presenting?(()=>{
        const step=presenting.steps[presenting.index], last=presenting.steps.length-1
        const go=(index:number)=>setPresenting({...presenting,index})
        return <section className="presenter" aria-labelledby="presenter-title">
          <div className="player-toolbar"><button aria-label={'Close '+presenting.title} disabled={busy} onClick={()=>setPresenting(undefined)}>←</button><h1 id="presenter-title">{presenting.title}</h1></div>
          <p className="step-count" aria-live="polite">Step {presenting.index+1} of {presenting.steps.length}</p>
          {step.kind==='fact'?<figure className="fact-card"><FactImage picture={factPicture(step.fact)}/><blockquote>{step.fact.text}</blockquote><figcaption>{step.fact.subject} · Source: {step.fact.source}</figcaption></figure>
          :<div className="lesson-video">
            {catalog.navigation!=='text'&&<img width="480" height="270" alt="" src={'/api/watch/media/'+step.video.id+'/picture'} onError={e=>{e.currentTarget.hidden=true}}/>}
            <h2>{step.video.title}</h2><p>{Math.ceil(step.video.duration_seconds/60)} min</p>
            <button id={'choice-'+step.video.id} data-choice disabled={busy} onClick={()=>action('play',step.video.id)}>Play video</button>
          </div>}
          <nav className="presenter-controls" aria-label="Move through the steps">
            <button disabled={presenting.index===0} onClick={()=>go(presenting.index-1)}>Back</button>
            {presenting.index<last?<button id="presenter-next" onClick={()=>go(presenting.index+1)}>Next</button>:<button id="presenter-next" onClick={()=>setPresenting(undefined)}>Finish</button>}
          </nav>
        </section>
      })():gameFormat?<Arcade key={gameFormat.id} format={gameFormat.id} name={gameFormat.name} menu={catalog.arcade!} classroom={catalog.kind==='classroom'}
        close={closeGame} expired={()=>void refresh()}/>
      :<section className="discovery">
        {catalog.kind==='classroom'&&(Boolean(catalog.lessons?.length)||Boolean(catalog.facts?.length))&&<nav className="classroom-start" aria-label="Classroom">
          <h1>Classroom</h1>
          <div className="actions">
            {catalog.lessons?.map(lesson=><button key={lesson.id} data-choice disabled={busy} onClick={()=>setPresenting({title:lesson.title,steps:lesson.steps,index:0})}>{lesson.title}</button>)}
            {Boolean(catalog.facts?.length)&&<button className="surprise" disabled={busy} onClick={()=>{
              const cards=[...(catalog.facts||[])].sort(()=>Math.random()-.5).slice(0,20).map(fact=>({kind:'fact' as const,fact}))
              setPresenting({title:'Fact cards',steps:cards,index:0})
            }}>Fact cards</button>}
          </div>
        </nav>}
        <div className="discovery-heading"><h1>Choose a video</h1>
          <nav className="quick-bar" aria-label="Viewing choices">
            {visible.length>0&&<button className="surprise" disabled={busy} onClick={()=>action('play',visible[Math.floor(Math.random()*visible.length)].id)}>Surprise me</button>}
          </nav>
        </div>
        <div className="choice-board" ref={strip} onScroll={updateEdges}>{lanes.map((lane,laneIndex)=><div className="choice-lane" key={laneIndex}>{lane.map(group=><section className="subject-row" key={group.items[0].subject.trim().toLowerCase()} aria-label={group.label}>

          <ul className="picture-wall">{group.items.map((m,index)=><li key={m.id} className={index===0?'starts-topic':undefined}>
          {index===0&&<h2 className="topic-bookend" title={group.label}>
            {catalog.navigation!=='text'&&<span className="topic-portrait">
              <TopicBadge subject={group.label}/>
            </span>}
            <span className="bookend-label">{group.label}</span>
          </h2>}
          <button id={'choice-'+m.id} data-choice aria-label={m.title} disabled={busy} onClick={()=>action('play',m.id)}>
            {catalog.navigation!=='text'&&<span className="cover"><span className="cover-fallback">{m.title}</span><img loading="lazy" width="480" height="270" alt="" src={'/api/watch/media/'+m.id+'/picture'} onError={e=>{e.currentTarget.hidden=true}}/><span className="play-dot" aria-hidden="true">▶</span></span>}
            {catalog.navigation!=='visual'&&<strong>{m.title}</strong>}
          </button><div className="tile-foot"><span>{catalog.discovery.reading==='detail'&&m.subject&&m.subject+' · '}{Math.ceil(m.duration_seconds/60)} min</span>
          <details><summary aria-label={'Options for '+m.title}>☰</summary>
            <button disabled={busy} onClick={()=>mark(m)}>Save for later</button>
          </details></div></li>)}</ul></section>)}</div>)}</div>
        {(edges.back||edges.next)&&<nav className="strip-controls" aria-label="Move along the videos">
          <button aria-label="Move left" aria-disabled={!edges.back} onClick={()=>turn(-1)}>←</button>
          <button aria-label="Move right" aria-disabled={!edges.next} onClick={()=>turn(1)}>→</button>
        </nav>}
        {!visible.length&&<p className="empty-shelf">No videos are available for this session.</p>}

      </section>)}
    </>}
  </main>
}
