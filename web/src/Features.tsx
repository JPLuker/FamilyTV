import {useEffect,useState} from 'react'
import {ApiError,errorMessage,request} from './api'
import {PurposeChoice,type Purpose} from './Purpose'

export type Features={facts:boolean;games:boolean;together:boolean;lessons:boolean;youtube:boolean}
export const allFeatures:Features={facts:true,games:true,together:true,lessons:true,youtube:true}

// What a household starts with before it chooses. YouTube stays off until a parent asks for it.
export function suggestedFeatures(purpose:Purpose):Features{
  return {facts:true,games:true,together:purpose!=='classroom',lessons:purpose==='classroom',youtube:false}
}

export type Household={purpose:Purpose;features:Features;chosen:boolean}

// Where FamilyTV is used and what it does. The dashboard hides whatever is off.
// Until it loads, or for a household that set up before these choices existed, everything shows.
export function useHousehold(revision:number,signedIn:boolean):Household{
  const [household,setHousehold]=useState<Household>({purpose:'',features:allFeatures,chosen:false})
  useEffect(()=>{
    if(!signedIn)return
    let live=true
    request<{purpose?:Purpose;features?:Features;setup?:{features?:boolean}}>('admin').then(r=>{
      if(live)setHousehold({purpose:r.purpose||'',features:{...allFeatures,...r.features},chosen:Boolean(r.setup?.features)})
    }).catch(()=>{/* The rest of the dashboard shows connection problems. */})
    return ()=>{live=false}
  },[revision,signedIn])
  return household
}

type Choice=[keyof Features,string,string]
function choicesFor(purpose:Purpose):Choice[]{
  const classroom=purpose==='classroom'
  const list:Choice[]=[
    ['facts','Fun facts','A short fact on screen when a video ends.'],
    ['games','Learning games',classroom?'Quick games with team scores that you send to the class screen.':'Quick games that you send to a child’s screen from here. They use the fun facts.'],
  ]
  if(purpose!=='classroom')list.push(['together','Watch together','One profile for two or more children who watch at the same time.'])
  if(purpose!=='home')list.push(['lessons','Lessons','Videos and facts in an order you choose, for a class.'])
  list.push(['youtube','Add videos from YouTube','Save a video into your library from a YouTube link.'])
  return list
}

// Used by the setup step and by Setup choices in the dashboard, so both ask the same way.
export function FeatureChoice({purpose,value,chosen,button,saved,onError}:{purpose:Purpose;value:Features;chosen:boolean;button:string;saved:(f:Features)=>void;onError:(e:unknown)=>void}){
  const start=chosen?value:suggestedFeatures(purpose)
  const [picked,setPicked]=useState<Features>(start)
  const [busy,setBusy]=useState(false)
  useEffect(()=>setPicked(chosen?value:suggestedFeatures(purpose)),[purpose,value,chosen])
  const choices=choicesFor(purpose)
  async function save(e:React.FormEvent){
    e.preventDefault();setBusy(true)
    // Choices that this setting doesn't show are saved as they were, so switching home and classroom loses nothing.
    const body={...picked,games:picked.games&&picked.facts}
    try{await request('admin/features','PUT',body);saved(body)}catch(error){onError(error)}finally{setBusy(false)}
  }
  return <form onSubmit={save} className="setup-form feature-choice">
    <fieldset disabled={busy}><legend className="visually-hidden">What FamilyTV does</legend>
      {choices.map(([key,label,detail])=>{
        const needsFacts=key==='games'&&!picked.facts
        return <label key={key} className="feature">
          <input type="checkbox" checked={picked[key]&&!needsFacts} disabled={needsFacts} onChange={e=>setPicked({...picked,[key]:e.target.checked})}/>
          <span><strong>{label}</strong><span>{needsFacts?'Turn on fun facts to use games.':detail}</span></span>
        </label>
      })}
    </fieldset>
    <p className="hint">Videos, approvals, time limits and the parent PIN are always on.</p>
    <button className="primary" disabled={busy}>{busy?'Saving…':button}</button>
  </form>
}

// The dashboard setting: change where FamilyTV is used, and what it does, at any time.
export function SetupChoices({household,onExpired,onSaved}:{household:Household;onExpired:()=>void;onSaved:()=>void}){
  const [message,setMessage]=useState('')
  const fail=(e:unknown)=>{
    if(e instanceof ApiError&&e.status===401)onExpired()
    else setMessage(errorMessage(e))
  }
  return <details id="setup-choices"><summary>Setup choices</summary><div className="setup-form">
    <p>These only change what shows. Nothing you made is deleted, and you can change them back.</p>
    <h3>Where you use FamilyTV</h3>
    <PurposeChoice value={household.purpose} saved={p=>{setMessage(p==='home'?'Saved. FamilyTV is set up for home.':'Saved. FamilyTV is set up for a classroom.');onSaved()}} onError={fail}/>
    <h3>What FamilyTV does</h3>
    <FeatureChoice purpose={household.purpose} value={household.features} chosen={household.chosen} button="Save choices" saved={()=>{setMessage('Saved. Anything turned off is hidden.');onSaved()}} onError={fail}/>
    {message&&<p role="status">{message}</p>}
  </div></details>
}
