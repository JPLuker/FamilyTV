import type {ArcadeMenu} from './Arcade'

export type ArcadeSettings={enabled?:boolean;off?:string[];easy?:boolean;sound?:boolean;read_aloud?:boolean;teams?:boolean}
export const gameFormats:ArcadeMenu['formats']=[{id:'quiz',name:'Quiz'},{id:'truefalse',name:'True or false'}]

// Games are off until a parent turns them on. Questions come only from the
// fact library: prepared questions, or "which topic is this fact about?".
export default function GameSettings({value,classroom,change}:{value:ArcadeSettings;classroom:boolean;change:(v:ArcadeSettings)=>void}){
  const off=value.off||[]
  return <details><summary>Games</summary>
    <p className="hint">Short quiz rounds built from the fact library. A round is 5 questions, has no timer and never starts another round by itself.</p>
    <label className="toggle"><input type="checkbox" checked={Boolean(value.enabled)} onChange={e=>change({...value,enabled:e.target.checked})}/> Show games</label>
    {value.enabled&&<>
      <fieldset><legend>Games to show</legend>
        {gameFormats.map(f=><label className="toggle" key={f.id}><input type="checkbox" checked={!off.includes(f.id)} onChange={e=>change({...value,off:e.target.checked?off.filter(id=>id!==f.id):[...off,f.id]})}/> {f.name}</label>)}
      </fieldset>
      <label className="toggle"><input type="checkbox" checked={Boolean(value.easy)} onChange={e=>change({...value,easy:e.target.checked})}/> Easier quiz (two answers instead of three)</label>
      <label className="toggle"><input type="checkbox" checked={Boolean(value.sound)} onChange={e=>change({...value,sound:e.target.checked})}/> Sounds for right and wrong answers</label>
      <label className="toggle"><input type="checkbox" checked={Boolean(value.read_aloud)} onChange={e=>change({...value,read_aloud:e.target.checked})}/> Read questions aloud</label>
      {classroom&&<label className="toggle"><input type="checkbox" checked={Boolean(value.teams)} onChange={e=>change({...value,teams:e.target.checked})}/> Keep score for two teams</label>}
    </>}
  </details>
}
