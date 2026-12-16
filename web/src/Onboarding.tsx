import {useCallback,useEffect,useState,type ReactNode} from 'react'
import {ApiError,errorMessage,request} from './api'
import ArtPlaceholder from './ArtPlaceholder'
import {avatars} from './avatars'
import {scanSummary} from './CatalogTools'
import {grades} from './FactLibrary'
import {allFeatures,suggestedFeatures,type Features} from './Features'
import {VideoToolsDetails,type Folder,type Places} from './LibraryFolder'
import type {ReviewedMedia} from './MediaReview'
import PhoneLink from './PhoneLink'
import {purposeChoices,type Purpose} from './Purpose'
import {firstOpenStep,stepCount,stepDone,stepNames,type Setup} from './SetupGuide'

// First-run setup, one question per page, like a game's or a phone's first run.
// "new" starts before the parent account exists. "guide" picks up where setup stopped.
// "choices" asks only where FamilyTV is used and what it does, to change them later.
export type Mode='new'|'guide'|'choices'
type Profile={id:string;name:string;kind?:string;avatar?:string}
type Scan={running:boolean;finished:number;imported:number;skipped:number;failed:number;last_error?:string}
type Admin={setup:Setup;purpose?:Purpose;features?:Features}
type Option={value:string;label:string;detail?:string;badge?:string;icon?:string}
type Data={setup:Setup;profiles:Profile[];places:Places|null|undefined;purpose:Purpose}

type Page={
  question:ReactNode
  lede?:ReactNode
  body?:ReactNode
  art?:ReactNode
  next:{label:string;disabled?:boolean;run:()=>Promise<string|void>|string|void}
  other?:{label:string;run:()=>Promise<string|void>|string|void}
  skip?:boolean
}

// Big answer cards. The first answer that fits is already picked, so a parent can just continue.
function BigChoice({legend,name,options,value,onChange,grid}:{legend:string;name:string;options:Option[];value:string;onChange:(v:string)=>void;grid?:boolean}){
  return <fieldset className={'big-choice'+(grid?' grid':'')}><legend className="visually-hidden">{legend}</legend>
    {options.map(o=><label key={o.value}>
      <input type="radio" name={name} value={o.value} checked={value===o.value} onChange={()=>onChange(o.value)}/>
      {o.icon&&<span className="choice-icon" aria-hidden="true">{o.icon}</span>}
      <span className="choice-text"><strong>{o.label}</strong>{o.detail&&<span>{o.detail}</span>}</span>
      {o.badge&&<em className="choice-badge">{o.badge}</em>}
    </label>)}
  </fieldset>
}

function yesNo(value:boolean,suggested:boolean,yes:[string,string],no:[string,string]):Option[]{
  return [
    {value:'yes',label:yes[0],detail:yes[1],badge:suggested?'Suggested':undefined},
    {value:'no',label:no[0],detail:no[1],badge:suggested?undefined:'Suggested'},
  ]
}

function sectionOf(id:string){
  if(id==='welcome')return -1
  if(id==='where')return 0
  if(id==='account')return 1
  if(id.startsWith('feat-'))return 2
  if(['tools','place','folder','scan'].includes(id))return 3
  if(id.startsWith('child-')||id.startsWith('class-'))return 4
  if(id.startsWith('approve:'))return 5
  if(id.startsWith('pin'))return 6
  if(id.startsWith('screen-'))return 7
  return 8
}
const watchers=(profiles:Profile[])=>profiles.filter(p=>p.kind!=='together')

// The first page of each part, from what is already set up.
function entryFor(part:number,d:Data):string{
  const classroom=d.purpose==='classroom'
  switch(part){
  case 0:return 'where'
  case 1:case 2:return 'feat-facts'
  case 3:return d.places&&!d.places.video_tools&&d.places.video_tools_status!=='downloading'&&d.places.video_tools_offer?'tools':d.places?'place':'folder'
  case 4:{
    const mine=d.profiles.filter(p=>classroom?p.kind==='classroom':!p.kind)
    return (classroom?'class-':'child-')+(mine.length?'more':'name')
  }
  case 5:return 'approve:'+(watchers(d.profiles)[0]?.id||'none')
  case 6:return 'pin'
  case 7:return 'screen-name'
  default:return 'done'
  }
}

function Progress({part,names}:{part:number;names:string[]}){
  if(part<0||part>=stepCount)return null
  return <div className="ob-progress">
    <p className="ob-eyebrow"><span>Step {part+1} of {stepCount}</span> · {names[part]}</p>
    <ol aria-hidden="true">{names.map((n,i)=><li key={n} className={i<part?'done':i===part?'current':''}/>)}</ol>
  </div>
}

const navigationModes:Option[]=[
  {value:'visual',label:'Pictures',detail:'Best for children who don’t read yet.',icon:'🖼️'},
  {value:'visual-text',label:'Pictures and words',detail:'For early readers.',icon:'🔤'},
  {value:'text',label:'Words',detail:'For confident readers.',icon:'📖'},
]

export default function Onboarding({mode:startMode,start,onSignedIn,onClose,onExpired,onChanged}:{mode:Mode;start?:number;onSignedIn:()=>void;onClose:()=>void;onExpired:()=>void;onChanged:()=>void}){
  const [mode]=useState(startMode)
  const [signedIn,setSignedIn]=useState(startMode!=='new')
  const [history,setHistory]=useState<string[]>(startMode==='new'?['welcome']:startMode==='choices'?['where']:[])
  const [dir,setDir]=useState<'forward'|'back'>('forward')
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const [admin,setAdmin]=useState<Admin>()
  const [profiles,setProfiles]=useState<Profile[]>([])
  const [places,setPlaces]=useState<Places|null>()
  const [purpose,setPurpose]=useState<Purpose>('')
  const [draft,setDraft]=useState<Features>()
  const [password,setPassword]=useState('')
  const [showPassword,setShowPassword]=useState(false)
  const [placePath,setPlacePath]=useState('')
  const [folder,setFolder]=useState<Folder>()
  const [scan,setScan]=useState<Scan>()
  const [childName,setChildName]=useState('')
  const [avatar,setAvatar]=useState('star')
  const [navigation,setNavigation]=useState('visual')
  const [grade,setGrade]=useState('')
  const [another,setAnother]=useState('no')
  const [media,setMedia]=useState<ReviewedMedia[]>()
  const [chosen,setChosen]=useState<string[]>([])
  const [pin,setPin]=useState('')
  const [pinAgain,setPinAgain]=useState('')
  const [changingPin,setChangingPin]=useState(false)
  const [screenName,setScreenName]=useState('')
  const [allowStart,setAllowStart]=useState('yes')
  const [code,setCode]=useState('')
  const [screensBefore,setScreensBefore]=useState(0)
  const page=history[history.length-1]||''
  const part=sectionOf(page)
  const classroom=purpose==='classroom'
  const names=stepNames(purpose)
  const kids=classroom?'students':'children'

  const fail=useCallback((e:unknown)=>{
    if(e instanceof ApiError&&e.status===401)onExpired()
    else setError(errorMessage(e))
  },[onExpired])
  const load=useCallback(async()=>{
    const [a,list,where]=await Promise.all([
      request<Admin>('admin'),
      request<{profiles:Profile[]}>('profiles'),
      // A server install has no places to pick from: its videos folder is set when it's installed.
      request<Places>('media/places').catch(e=>{if(e instanceof ApiError&&e.status===404)return null;throw e}),
    ])
    setAdmin(a);setProfiles(list.profiles||[]);setPlaces(where)
    return {a,profiles:list.profiles||[],places:where}
  },[])
  const data=():Data=>({setup:admin!.setup,profiles,places,purpose})

  // Once signed in, load what's set up and, when picking up from the dashboard, open the right page.
  useEffect(()=>{
    if(!signedIn)return
    let live=true
    load().then(d=>{
      if(!live)return
      const saved=d.a.purpose||''
      setPurpose(old=>old||saved)
      setHistory(h=>h.length?h:[entryFor(start??firstOpenStep(d.a.setup),{setup:d.a.setup,profiles:d.profiles,places:d.places,purpose:saved})])
    }).catch(e=>{if(live)fail(e)})
    return ()=>{live=false}
  },[signedIn,load,fail,start])

  // Each new page starts at its question, for keyboards and screen readers alike.
  useEffect(()=>{document.getElementById('setup-title')?.focus()},[page])

  // The pages that wait on something else look again on their own.
  useEffect(()=>{
    if(!places||places.video_tools_status!=='downloading'||part!==3)return
    const timer=setInterval(()=>{request<Places>('media/places').then(p=>setPlaces(old=>old&&{...old,...p})).catch(()=>{/* Next time. */})},3000)
    return ()=>clearInterval(timer)
  },[places,part])
  useEffect(()=>{
    if(page!=='scan')return
    let live=true
    let timer:ReturnType<typeof setTimeout>
    async function poll(){
      try{
        const state=await request<Scan>('media/library-scan')
        if(!live)return
        setScan(state)
        if(state.running){timer=setTimeout(poll,800);return}
        await load();onChanged()
      }catch(e){if(live)fail(e)}
    }
    void poll()
    return ()=>{live=false;clearTimeout(timer)}
  },[page,load,fail,onChanged])
  useEffect(()=>{
    if(!page.startsWith('approve:'))return
    let live=true
    setChosen([])
    request<{media:ReviewedMedia[]}>('media').then(r=>{if(live)setMedia(r.media)}).catch(e=>{if(live)fail(e)})
    return ()=>{live=false}
  },[page,fail])
  useEffect(()=>{
    if(page!=='folder'||folder)return
    request<Folder>('media/library-folder').then(setFolder).catch(fail)
  },[page,folder,fail])
  const linked=Boolean(admin&&code&&admin.setup.screens>screensBefore)
  useEffect(()=>{
    if(page!=='screen-code'||linked)return
    const timer=setInterval(()=>{request<Admin>('admin').then(setAdmin).catch(()=>{/* Next time. */})},3000)
    return ()=>clearInterval(timer)
  },[page,linked])

  function go(id:string){setError('');setDir('forward');setHistory(h=>[...h,id])}
  function back(){
    setError('');setDir('back')
    setHistory(h=>{
      if(h.length>1)return h.slice(0,-1)
      // Opened partway through, from the dashboard: go back to the part before.
      let before=sectionOf(h[0])-1
      if(before===1)before=0
      return before<0||!admin?h:[entryFor(before,data())]
    })
  }
  const canBack=history.length>1||(part>0&&part<=stepCount&&signedIn&&mode!=='choices')
  async function act(run:()=>Promise<string|void>|string|void){
    setBusy(true);setError('')
    try{const next=await run();if(next)go(next)}catch(e){fail(e)}finally{setBusy(false)}
  }
  async function refresh(){const d=await load();onChanged();return d}

  // What FamilyTV does: one question for each extra.
  const features=draft??(admin?.setup.features?{...allFeatures,...admin.features}:suggestedFeatures(purpose))
  const suggested=suggestedFeatures(purpose)
  const featurePages=['feat-facts',...(features.facts?['feat-games']:[]),classroom?'feat-lessons':'feat-together','feat-youtube']
  function setFeature(key:keyof Features,on:boolean){setDraft({...features,[key]:on})}
  async function afterFeature(id:string){
    const i=featurePages.indexOf(id)
    if(i<featurePages.length-1)return featurePages[i+1]
    await request('admin/features','PUT',{...features,games:features.games&&features.facts})
    setDraft(undefined)
    const d=await refresh()
    if(mode==='choices')return 'saved'
    return entryFor(3,{setup:d.a.setup,profiles:d.profiles,places:d.places,purpose})
  }
  function featurePage(id:string,key:keyof Features,question:string,yes:[string,string],no:[string,string],lede?:string):Page{
    return {question,lede,
      body:<BigChoice legend={question} name={key} value={features[key]?'yes':'no'} onChange={v=>setFeature(key,v==='yes')} options={yesNo(features[key],suggested[key],yes,no)}/>,
      next:{label:'Continue',run:()=>afterFeature(id)}}
  }

  const watching=watchers(profiles)
  const mine=profiles.filter(p=>classroom?p.kind==='classroom':!p.kind)
  const nextAfterProfiles=()=>entryFor(5,data())

  function render():Page{
    switch(true){
    case page==='welcome':return {
      art:<ArtPlaceholder spot="setup-welcome" label="Welcome art" className="ob-art"/>,
      question:'Welcome to FamilyTV',
      lede:'Let’s get your TV ready. It takes about five minutes, one question at a time, and you can change any answer later.',
      next:{label:'Let’s start',run:()=>'where'}}
    case page==='where':return {
      question:'Where will you use FamilyTV?',
      lede:'FamilyTV only shows what fits. You can change this later.',
      body:<BigChoice legend="Where you’ll use FamilyTV" name="purpose" value={purpose} onChange={v=>{setPurpose(v as Purpose);if(!admin?.setup.features)setDraft(undefined)}}
        options={purposeChoices.map(([value,label,detail])=>({value,label,detail,icon:value==='home'?'🏠':'🏫'}))}/>,
      next:{label:'Continue',disabled:!purpose,run:async()=>{
        if(!signedIn)return 'account'
        if(purpose!==admin?.purpose){await request('admin/purpose','PUT',{purpose});await refresh()}
        return 'feat-facts'
      }}}
    case page==='account':return {
      question:'Choose a parent password',
      lede:classroom?'Only you sign in here. Students never see this password.':'Only grown-ups sign in here. Children never see this password.',
      body:<div className="ob-field">
        <label htmlFor="password">Password</label>
        <input id="password" type={showPassword?'text':'password'} aria-describedby="password-hint" autoComplete="new-password" minLength={12} maxLength={256} required value={password} onChange={e=>setPassword(e.target.value)}/>
        <p id="password-hint" className="hint">At least 12 characters. A short sentence is easy to remember.</p>
        <label className="toggle"><input type="checkbox" checked={showPassword} onChange={e=>setShowPassword(e.target.checked)}/> Show password</label>
      </div>,
      next:{label:'Create account',disabled:password.length<12,run:async()=>{
        await request('setup','POST',{password})
        await request('login','POST',{password,pin:''})
        setPassword('')
        // If saving the first answer fails, the dashboard asks it again.
        await request('admin/purpose','PUT',{purpose}).catch(()=>{})
        setSignedIn(true);onSignedIn()
        setDir('forward');setHistory(['feat-facts'])
      }}}
    case page==='feat-facts':return featurePage(page,'facts','Show a fun fact when a video ends?',
      ['Yes, show fun facts','A short fact appears on screen after each video.'],['No fun facts','Videos end the usual way.'],
      'Videos, approvals, time limits and the parent PIN are always on. The next few questions are about extras.')
    case page==='feat-games':return featurePage(page,'games',classroom?'Play learning games with your class?':'Send learning games to the TV?',
      ['Yes, add games',classroom?'Quick games with team scores. You start them from here.':'Quick games that use the fun facts. Only you can start one, from here.'],['No games','Fun facts only.'])
    case page==='feat-together':return featurePage(page,'together','Do your children ever watch together?',
      ['Yes, sometimes','Adds a watch-together profile for two or more children at once.'],['No, they watch on their own','Each child keeps their own profile.'])
    case page==='feat-lessons':return featurePage(page,'lessons','Do you want to plan lessons?',
      ['Yes, plan lessons','Put videos and facts in the order you choose.'],['Not now','You can turn lessons on later.'])
    case page==='feat-youtube':return featurePage(page,'youtube','Add videos from YouTube links?',
      ['Yes, from YouTube links','Saves a video into your library. This needs a free tool called yt-dlp.'],['No, just my own videos','FamilyTV plays the videos you already have.'])
    case page==='tools':return {
      question:'Can FamilyTV download FFmpeg?',
      lede:'FamilyTV needs this free program to read your videos. It’s made by the FFmpeg project, not by FamilyTV.',
      body:places?<div className="ob-reading"><VideoToolsDetails places={places}/></div>:null,
      next:{label:places?.video_tools_status==='failed'?'Try the download again':'Download FFmpeg',run:async()=>{
        const result=await request<{status:string;error:string}>('computer/video-tools','POST')
        setPlaces(p=>p&&{...p,video_tools:result.status==='ready',video_tools_status:result.status,video_tools_error:result.error})
        if(result.status==='failed')throw new Error(result.error||'The download didn’t work.')
        return 'place'
      }},
      other:{label:'Not now',run:()=>'place'},skip:true}
    case page==='place':{
      const list=places?.places||[]
      const value=placePath||list.find(p=>p.path===places?.current||p.name===places?.current)?.path||list[0]?.path||''
      return {
        question:'Where are your videos?',
        lede:'Pick the drive or folder that holds them. You’ll pick the exact folder next.',
        body:list.length?<BigChoice legend="Where your videos are" name="place" value={value} onChange={setPlacePath}
          options={list.map(p=>({value:p.path,label:p.name,detail:p.path,icon:'📁'}))}/>:
          <p>FamilyTV couldn’t find any folders. Plug in the drive with your videos, then reload this page.</p>,
        next:{label:'Continue',disabled:!value,run:async()=>{
          await request('media/places','PUT',{path:value})
          setPlacePath(value)
          setFolder(await request<Folder>('media/library-folder?path=.'))
          return 'folder'
        }},skip:true}
    }
    case page==='folder':{
      const top=places?.places.find(p=>p.path===placePath)?.name||places?.current||'Shared media'
      const where=folder?(folder.path==='.'?top:top+' / '+folder.path.split('/').join(' / ')):''
      const open=async(path:string)=>{setBusy(true);try{setFolder(await request<Folder>('media/library-folder?path='+encodeURIComponent(path)))}catch(e){fail(e)}finally{setBusy(false)}}
      return {
        question:'Which folder has your videos?',
        lede:'Open a folder to look inside. When you see your videos’ folder, choose Use this folder.',
        body:folder?<div className="folder-browser">
          <p className="folder-here" aria-live="polite"><span aria-hidden="true">📂 </span>{where}</p>
          {folder.path!=='.'&&<button type="button" className="quiet" disabled={busy} onClick={()=>open(folder.path.split('/').slice(0,-1).join('/')||'.')}>Back up a folder</button>}
          {folder.folders.length?<ul>{folder.folders.map(name=><li key={name}><button type="button" disabled={busy} onClick={()=>open(folder.path==='.'?name:folder.path+'/'+name)}><span aria-hidden="true">📁 </span>{name}</button></li>)}</ul>:<p className="hint">No folders inside this one.</p>}
        </div>:<p role="status">Loading…</p>,
        next:{label:'Use this folder',disabled:!folder,run:async()=>{
          await request('media/library-folder','PUT',{path:folder!.path})
          setScan(await request<Scan>('media/library-scan','POST'))
          return 'scan'
        }},skip:true}
    }
    case page==='scan':{
      const running=!scan||scan.running
      const tools=places&&!places.video_tools
      return {
        question:running?'Looking for videos…':scan.imported?`Found ${scan.imported} ${scan.imported===1?'video':'videos'}`:'No new videos here',
        lede:running?'This can take a minute for a big folder. You can carry on while it looks.':scan.imported?[classroom?'Nothing plays until you approve it. You’ll choose what each class watches in a moment.':'Nothing plays until you approve it. You’ll choose what each child watches in a moment.',...(scan.skipped||scan.failed?scanSummary({...scan,imported:0}).replace(/^No new videos\. /,''):'').split('\n')].filter(Boolean).join(' '):scanSummary(scan),
        body:<>
          {running&&<div className="ob-spinner" role="status" aria-label="Looking for videos"/>}
          {!running&&scan.imported>0&&<p className="ob-found" aria-hidden="true"><span>{scan.imported}</span> new {scan.imported===1?'video':'videos'} ready to approve</p>}
          {tools&&<p className="notice">{places.video_tools_status==='downloading'?'FamilyTV is still getting FFmpeg. Videos it can’t read yet are found again on the next scan.':'Without FFmpeg, FamilyTV can’t read your videos yet. You can download it from Media library on the dashboard.'}</p>}
        </>,
        next:{label:'Continue',run:()=>entryFor(4,data())},
        other:{label:'Pick a different folder',run:()=>{setFolder(undefined);return places?'place':'folder'}},skip:true}
    }
    case page==='child-name':return {
      question:mine.length?'What’s the next child’s name?':'What’s your child’s name?',
      lede:'Each child gets their own videos and limits.',
      body:<div className="ob-field"><label htmlFor="setup-child-name">Child’s name</label><input id="setup-child-name" maxLength={50} autoComplete="off" value={childName} onChange={e=>setChildName(e.target.value)}/></div>,
      next:{label:'Continue',disabled:!childName.trim(),run:()=>'child-picture'},skip:true}
    case page==='child-picture':return {
      question:`Pick a picture for ${childName.trim()}`,
      lede:'It shows next to their name on the TV, so they can find themselves.',
      body:<fieldset className="tile-choice big"><legend className="visually-hidden">Picture</legend>
        {Object.entries(avatars).map(([key,symbol])=><label key={key}><input type="radio" name="avatar" checked={avatar===key} onChange={()=>setAvatar(key)}/><span aria-hidden="true">{symbol}</span><span className="visually-hidden">{key}</span></label>)}
      </fieldset>,
      next:{label:'Continue',run:()=>'child-menus'},skip:true}
    case page==='child-menus':return {
      question:`How should menus look for ${childName.trim()}?`,
      body:<BigChoice legend="Menus show" name="navigation" value={navigation} onChange={setNavigation} options={navigationModes}/>,
      next:{label:`Add ${childName.trim()}`,run:async()=>{
        await request('profiles','POST',{name:childName.trim(),avatar,navigation})
        setChildName('');setAvatar('star');setNavigation('visual');setAnother('no')
        await refresh()
        return 'child-more'
      }},skip:true}
    case page==='class-name':return {
      question:mine.length?'What’s the next class called?':'What’s your class called?',
      lede:'One profile for the whole class. Students don’t need their own.',
      body:<div className="ob-field"><label htmlFor="setup-class-name">Class name</label><input id="setup-class-name" maxLength={50} placeholder="Room 12" autoComplete="off" value={childName} onChange={e=>setChildName(e.target.value)}/></div>,
      next:{label:'Continue',disabled:!childName.trim(),run:()=>'class-grade'},skip:true}
    case page==='class-grade':return {
      question:`What grade is ${childName.trim()}?`,
      lede:'FamilyTV picks fun facts and games that fit.',
      body:<BigChoice grid legend="Grade" name="grade" value={grade} onChange={setGrade}
        options={[{value:'',label:'Mixed grades'},...grades.map(g=>({value:g,label:g==='K'?'Kindergarten':'Grade '+g}))]}/>,
      next:{label:`Add ${childName.trim()}`,run:async()=>{
        await request('profiles','POST',{name:childName.trim(),kind:'classroom',grade,navigation:'visual-text'})
        setChildName('');setGrade('');setAnother('no')
        await refresh()
        return 'class-more'
      }},skip:true}
    case page==='child-more':case page==='class-more':return {
      question:classroom?'Add another class?':'Add another child?',
      lede:<>Added so far: {mine.map((p,i)=><span key={p.id}>{i>0&&', '}{!classroom&&<span aria-hidden="true">{avatars[p.avatar||'']} </span>}<strong>{p.name}</strong></span>)}</>,
      body:<BigChoice legend={classroom?'Add another class':'Add another child'} name="another" value={another} onChange={setAnother}
        options={[{value:'yes',label:'Yes, add another'},{value:'no',label:classroom?'No, that’s all my classes':'No, that’s everyone'}]}/>,
      next:{label:'Continue',run:()=>another==='yes'?(classroom?'class-name':'child-name'):nextAfterProfiles()},skip:true}
    case page.startsWith('approve:'):{
      const id=page.slice(8)
      const who=watching.find(p=>p.id===id)
      const after=()=>{const i=watching.findIndex(p=>p.id===id);return watching[i+1]?'approve:'+watching[i+1].id:'pin'}
      if(!who)return {
        question:classroom?'Add a class first':'Add a child first',
        lede:`Videos are approved for each ${classroom?'class':'child'}. You can add one from the dashboard later.`,
        next:{label:'Continue',run:()=>'pin'},skip:true}
      const waiting=(media||[]).filter(m=>!(m.review.profiles||[]).includes(id))
      const approved=(media||[]).length-waiting.length
      return {
        question:`What can ${who.name} watch?`,
        lede:`Tick the videos ${who.name} may watch. Nothing shows on the ${classroom?'screen':'TV'} until you approve it.`,
        body:!media?<p role="status">Loading videos…</p>:!media.length?<p>There are no videos yet. Once FamilyTV finds some, approve them from the dashboard.</p>:
          waiting.length===0?<p className="setup-count">Every video is approved for {who.name}.</p>:<fieldset className="video-picks"><legend className="visually-hidden">Videos</legend>
            <p className="setup-count">{approved} approved so far</p>
            <button type="button" className="quiet" onClick={()=>setChosen(chosen.length?[]:waiting.slice(0,100).map(m=>m.id))}>{chosen.length?'Clear':'Select all'}</button>
            <ul>{waiting.map(m=><li key={m.id}><label className="toggle"><input type="checkbox" checked={chosen.includes(m.id)} disabled={!chosen.includes(m.id)&&chosen.length>=100} onChange={e=>setChosen(e.target.checked?[...chosen,m.id]:chosen.filter(v=>v!==m.id))}/><span>{m.title}{m.metadata.series&&<span className="hint"> · {m.metadata.series}</span>}</span></label></li>)}</ul>
          </fieldset>,
        next:{label:chosen.length?`Approve ${chosen.length} for ${who.name}`:'Continue',run:async()=>{
          if(chosen.length){await request('approvals','POST',{ids:chosen.slice(0,100),profile:id,action:'approve'});await refresh()}
          return after()
        }},skip:true}
    }
    case page==='pin':return admin?.setup.pin&&!changingPin?{
      question:'Your parent PIN is set',
      lede:`You type it on the ${classroom?'classroom screen':'TV'} to start a video.`,
      next:{label:'Continue',run:()=>'screen-name'},
      other:{label:'Change PIN',run:()=>{setChangingPin(true)}}}:{
      question:'Choose a parent PIN',
      lede:`6 to 12 digits. You type it on the ${classroom?'classroom screen':'TV'} to start a video, so keep it from the ${kids}.`,
      body:<div className="ob-field"><label htmlFor="setup-pin">PIN</label><input id="setup-pin" className="pin-input" type="password" inputMode="numeric" autoComplete="new-password" maxLength={12} value={pin} onChange={e=>setPin(e.target.value.replace(/\D/g,''))}/></div>,
      next:{label:'Continue',disabled:!/^[0-9]{6,12}$/.test(pin),run:()=>{setPinAgain('');return 'pin-again'}},skip:true}
    case page==='pin-again':return {
      question:'Type your PIN again',
      lede:'Just to be sure it’s the one you meant.',
      body:<div className="ob-field"><label htmlFor="setup-pin-again">PIN again</label><input id="setup-pin-again" className="pin-input" type="password" inputMode="numeric" autoComplete="new-password" maxLength={12} value={pinAgain} onChange={e=>setPinAgain(e.target.value.replace(/\D/g,''))}/></div>,
      next:{label:'Save PIN',disabled:pinAgain.length<6,run:async()=>{
        if(pinAgain!==pin){setPin('');setPinAgain('');setDir('back');setHistory(h=>h.slice(0,-1));throw new Error('Those PINs didn’t match. Choose your PIN again.')}
        await request('admin/pin','PUT',{pin})
        setPin('');setPinAgain('');setChangingPin(false)
        await refresh()
        return 'screen-name'
      }},skip:true}
    case page==='screen-name':return {
      question:classroom?'What’s the classroom screen called?':'What’s the TV called?',
      lede:'A name helps when you have more than one. You can leave it blank.',
      body:<div className="ob-field"><label htmlFor="setup-screen-name">Screen name</label><input id="setup-screen-name" maxLength={60} placeholder={classroom?'Classroom TV':'Living room TV'} value={screenName} onChange={e=>setScreenName(e.target.value)}/></div>,
      next:{label:'Continue',run:async()=>{
        if(admin?.setup.pin)return 'screen-start'
        return pair(false)
      }},skip:true}
    case page==='screen-start':{
      const name=screenName.trim()||(classroom?'the classroom screen':'this TV')
      return {
        question:`Start videos on ${name} with your PIN?`,
        body:<BigChoice legend="Starting videos" name="allow-start" value={allowStart} onChange={setAllowStart} options={[
          {value:'yes',label:'Yes, with my PIN',detail:'Type your PIN on the screen to start a video.',badge:'Suggested'},
          {value:'no',label:'No, only from here',detail:'Start videos from this dashboard or your phone.'}]}/>,
        next:{label:'Get pairing code',run:()=>pair(allowStart==='yes')},skip:true}
    }
    case page==='screen-code':{
      const name=screenName.trim()
      return linked?{
        art:<div className="ob-celebrate" aria-hidden="true"><span>✓</span></div>,
        question:name?`${name} is linked`:'Your screen is linked',
        lede:`It’s ready to play the videos you approved.`,
        next:{label:'Finish',run:async()=>{await refresh();return 'done'}}}:{
        question:classroom?'Type this code on the classroom screen':'Type this code on your TV',
        body:<>
          <p className="pair-code" aria-label={'Pairing code '+code.split('').join(' ')}>{code}</p>
          <ol className="setup-steps"><li>Open FamilyTV on {classroom?'the classroom screen':'the TV or tablet'}.</li><li>Choose <strong>A child’s screen</strong>{classroom?'. That’s the choice for a screen students watch':''}.</li><li>Type this code. It works for 10 minutes.</li></ol>
          <p className="ob-waiting" role="status"><span className="ob-dots" aria-hidden="true"><i/><i/><i/></span> Waiting for the screen</p>
        </>,
        next:{label:'Finish',run:async()=>{await refresh();return 'done'}},
        other:{label:'Get a new code',run:()=>{setCode('');setDir('back');setHistory(h=>h.slice(0,-1))}}}
    }
    case page==='saved':return {
      art:<div className="ob-celebrate" aria-hidden="true"><span>✓</span></div>,
      question:'Your choices are saved',
      lede:'Anything turned off is hidden. Nothing you made is deleted, and you can change these again any time.',
      next:{label:'Back to the dashboard',run:()=>{onClose()}}}
    default:{
      const setup=admin?.setup
      const left=setup?Array.from({length:stepCount},(_,i)=>i).filter(i=>!stepDone(setup,i)):[]
      return {
        art:left.length===0?<div className="ob-celebrate party" aria-hidden="true"><span>✓</span>{Array.from({length:14},(_,i)=><i key={i}/>)}</div>:<ArtPlaceholder spot="setup-done" label="Finish art" className="ob-art"/>,
        question:left.length===0?'You’re all set!':'Nice work. You’re nearly there',
        lede:left.length===0?(classroom?'Start a video from the classroom screen with your PIN, or from your class on the dashboard.':'Start a video from the TV with your PIN, or from a child’s profile on the dashboard.'):
          `${left.length} ${left.length===1?'step is':'steps are'} left. You can finish ${left.length===1?'it':'them'} any time from the dashboard.`,
        body:<>
          {setup&&<ul className="ob-summary" aria-label="Setup">{names.map((n,i)=><li key={n} className={stepDone(setup,i)?'done':''}><span aria-hidden="true">{stepDone(setup,i)?'✓':'○'}</span> {n}<span className="visually-hidden">{stepDone(setup,i)?': done':': not yet'}</span></li>)}</ul>}
          <PhoneLink/>
        </>,
        next:{label:'Open dashboard',run:()=>{onClose()}}}
    }
    }
  }
  async function pair(start:boolean){
    const result=await request<{code?:string}>('devices','POST',{name:screenName.trim(),allow_start:start})
    setScreensBefore(admin?.setup.screens||0)
    setCode(result.code||'')
    return 'screen-code'
  }

  if(!page||(signedIn&&!admin))return <section className="setup ob" aria-busy="true"><p role="status">{error||'Loading…'}</p></section>
  const p=render()
  const skipTo=part>=3&&part<stepCount?entryFor(part+1,data()):''
  return <section className="setup ob" data-dir={dir} aria-labelledby="setup-title">
    {mode==='choices'?<p className="ob-eyebrow">Setup choices</p>:<Progress part={part} names={names}/>}
    <form onSubmit={e=>{e.preventDefault();if(!busy&&!p.next.disabled)void act(p.next.run)}}>
      <div className="ob-body" key={page}>
        {p.art}
        <h1 id="setup-title" tabIndex={-1}>{p.question}</h1>
        {p.lede&&<p className="setup-lede">{p.lede}</p>}
        {p.body}
        {error&&<p role="alert">{error}</p>}
      </div>
      <div className="setup-nav">
        {canBack&&<button type="button" className="quiet" disabled={busy} onClick={back}>Back</button>}
        {p.other&&<button type="button" className="quiet" disabled={busy} onClick={()=>void act(p.other!.run)}>{p.other.label}</button>}
        <button className="primary next" disabled={busy||p.next.disabled}>{busy?'One moment…':p.next.label}</button>
      </div>
      {signedIn&&page!=='done'&&page!=='saved'&&<div className="ob-foot">
        {p.skip&&skipTo&&mode!=='choices'&&<button type="button" className="link" disabled={busy} onClick={()=>go(skipTo)}>Skip this step</button>}
        <button type="button" className="link" disabled={busy} onClick={onClose}>{mode==='choices'?'Cancel':'Finish later'}</button>
      </div>}
    </form>
  </section>
}
