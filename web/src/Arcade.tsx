import {useEffect,useRef,useState} from 'react'
import {ApiError,errorMessage,request} from './api'

export type ArcadeMenu={formats:{id:string;name:string}[];sound:boolean;read_aloud:boolean;teams:boolean}
type Question={prompt:string;fact?:string;choices:string[];answer:number;source:string}

let audio:AudioContext|undefined
function chime(right:boolean){
  try{
    audio??=new AudioContext()
    const notes=right?[523,784]:[262]
    notes.forEach((hz,i)=>{
      const tone=audio!.createOscillator(),gain=audio!.createGain(),at=audio!.currentTime+i*.12
      tone.frequency.value=hz;gain.gain.setValueAtTime(.12,at);gain.gain.exponentialRampToValueAtTime(.001,at+.3)
      tone.connect(gain).connect(audio!.destination);tone.start(at);tone.stop(at+.3)
    })
  }catch{/* Sound is optional. */}
}
function say(text:string){
  if(!('speechSynthesis' in window))return
  const voice=speechSynthesis.getVoices().find(v=>v.localService)
  speechSynthesis.cancel()
  const utterance=new SpeechSynthesisUtterance(text)
  if(voice)utterance.voice=voice
  speechSynthesis.speak(utterance)
}

// One short, untimed round. Nothing starts another round by itself.
export default function Arcade({format,name,menu,classroom,close,expired}:{format:string;name:string;menu:ArcadeMenu;classroom:boolean;close:()=>void;expired:()=>void}){
  const [questions,setQuestions]=useState<Question[]>()
  const [error,setError]=useState('')
  const [index,setIndex]=useState(0)
  const [picked,setPicked]=useState<number>()
  const [score,setScore]=useState(0)
  const [teams,setTeams]=useState([0,0])
  const [point,setPoint]=useState<number>()
  const [round,setRound]=useState(0)
  const root=useRef<HTMLElement>(null)
  useEffect(()=>{
    let live=true
    setQuestions(undefined);setError('');setIndex(0);setPicked(undefined);setScore(0);setTeams([0,0]);setPoint(undefined)
    request<{questions:Question[]}>('watch/arcade/'+format).then(r=>{if(live)setQuestions(r.questions)}).catch(e=>{
      if(!live)return
      if(e instanceof ApiError&&e.status===403)expired()
      else setError(errorMessage(e))
    })
    return ()=>{live=false}
  },[format,round])
  const question=questions?.[index]
  const done=Boolean(questions)&&index>=(questions?.length||0)
  const revealed=picked!==undefined
  useEffect(()=>{
    if(!questions)return
    const focus=root.current?.querySelector<HTMLElement>(revealed||done?'.game-next':'.game-choices button')
    focus?.focus({preventScroll:true})
    if(menu.read_aloud&&question&&!revealed)say(question.prompt+'. '+(question.fact?question.fact+'. ':'')+question.choices.join(', or '))
  },[questions,index,revealed,done])
  function pick(choice:number){
    if(revealed||!question)return
    setPicked(choice)
    const right=choice===question.answer
    if(right)setScore(score+1)
    if(menu.sound)chime(right)
    if(menu.read_aloud)say(right?'Right!':'The answer is '+question.choices[question.answer])
  }
  function next(){
    if(point!==undefined)setTeams(teams.map((n,i)=>i===point?n+1:n))
    setPicked(undefined);setPoint(undefined);setIndex(index+1)
  }
  const teamPlay=classroom&&menu.teams
  return <section className="game" aria-labelledby="game-title" ref={root}>
    <div className="player-toolbar"><button aria-label={'Close '+name} onClick={close}>←</button><h1 id="game-title">{name}</h1></div>
    {error&&<p role="alert">{error}</p>}
    {!questions&&!error&&<p role="status">Getting questions…</p>}
    {question&&<>
      <p className="step-count" aria-live="polite">Question {index+1} of {questions!.length}</p>
      <figure className="fact-card game-card">
        <blockquote>{question.prompt}</blockquote>
        {question.fact&&format==='quiz'&&<p className="game-fact">{question.fact}</p>}
      </figure>
      <div className="game-choices" role="group" aria-label="Answers">
        {question.choices.map((choice,i)=><button key={choice} aria-pressed={picked===i}
          className={revealed?(i===question.answer?'right':picked===i?'wrong':''):''}
          aria-disabled={revealed} onClick={()=>pick(i)}>{choice}</button>)}
      </div>
      {revealed&&<div className="game-feedback" role="status">
        {teamPlay?<p><strong>The answer is {question.choices[question.answer]}.</strong></p>
          :picked===question.answer?<p><strong>Right!</strong></p>:<p><strong>Not quite.</strong> The answer is {question.choices[question.answer]}.</p>}
        {format==='truefalse'&&question.fact&&question.answer===1&&<p>{question.fact}</p>}
        <small>Source: {question.source}</small>
      </div>}
      {teamPlay&&revealed&&<div className="game-teams" role="group" aria-label="Which team got it">
        {['Team A','Team B'].map((team,i)=><button key={team} aria-pressed={point===i} onClick={()=>setPoint(point===i?undefined:i)}>{team} got it</button>)}
      </div>}
      {revealed&&<button className="game-next" onClick={next}>{index+1<questions!.length?'Next question':'See score'}</button>}
    </>}
    {done&&<div className="game-end">
      <h2>{teamPlay?`Team A ${teams[0]} · Team B ${teams[1]}`:`You got ${score} of ${questions!.length}`}</h2>
      <div className="presenter-controls">
        <button className="game-next" onClick={()=>setRound(round+1)}>Play again</button>
        <button onClick={close}>Back to videos</button>
      </div>
    </div>}
  </section>
}
