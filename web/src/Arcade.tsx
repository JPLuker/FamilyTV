import {useEffect,useRef,useState} from 'react'
import {ApiError,errorMessage,request} from './api'
import ArtPlaceholder from './ArtPlaceholder'
import MemoryBoard from './MemoryBoard'

type Mood='idle'|'think'|'happy'|'oops'|'cheer'

export type ArcadeMenu={formats:{id:string;name:string}[];sound:boolean;read_aloud:boolean;teams:boolean}
type Question={prompt:string;fact?:string;learn?:string;choices:string[];answer:number;source:string;picture?:string;credit?:string}
const pictureSrc=(q:Question)=>'/api/watch/'+q.picture

let audio:AudioContext|undefined
function play(notes:number[],step=.12){
  try{
    audio??=new AudioContext()
    notes.forEach((hz,i)=>{
      const tone=audio!.createOscillator(),gain=audio!.createGain(),at=audio!.currentTime+i*step
      tone.type='square';tone.frequency.value=hz
      gain.gain.setValueAtTime(.06,at);gain.gain.exponentialRampToValueAtTime(.001,at+step*2)
      tone.connect(gain).connect(audio!.destination);tone.start(at);tone.stop(at+step*2)
    })
  }catch{/* Sound is optional. */}
}
const sounds={right:[523,659,784],wrong:[330,262],fanfare:[523,659,784,1047,784,1047]}
function say(text:string){
  if(!('speechSynthesis' in window))return
  const voice=speechSynthesis.getVoices().find(v=>v.localService)
  speechSynthesis.cancel()
  const utterance=new SpeechSynthesisUtterance(text)
  if(voice)utterance.voice=voice
  speechSynthesis.speak(utterance)
}

const nudges=['Take your time.','What do you think?','You can do it!','Think it over.']
const cheers=['Brain power!','You\'re on fire!','Super smart!','Out of this world!','Way to go!']
const ranks=['Warming Up!','Brave Beginner!','Rising Star!','Bright Explorer!','Star Thinker!','Super Brain!']
const letters=['A','B','C']
function starsFor(score:number,total:number){return score===total?3:score*5>=total*3?2:score>0?1:0}

function Star({on,className=''}:{on:boolean;className?:string}){
  return <svg className={'star '+(on?'on ':'')+className} viewBox="0 0 24 24" aria-hidden="true"><path d="M12 2.5l2.9 6 6.6.8-4.9 4.5 1.3 6.5L12 17l-5.9 3.3 1.3-6.5L2.5 9.3l6.6-.8z"/></svg>
}

// One short, untimed round. Nothing starts another round by itself.
export default function Arcade({format,name,menu,classroom,close,expired}:{format:string;name:string;menu:ArcadeMenu;classroom:boolean;close:()=>void;expired:()=>void}){
  const [questions,setQuestions]=useState<Question[]>()
  const [error,setError]=useState('')
  const [index,setIndex]=useState(0)
  const [picked,setPicked]=useState<number>()
  const [results,setResults]=useState<boolean[]>([])
  const [teams,setTeams]=useState([0,0])
  const [point,setPoint]=useState<number>()
  const root=useRef<HTMLElement>(null)
  useEffect(()=>{
    let live=true
    setQuestions(undefined);setError('');setIndex(0);setPicked(undefined);setResults([]);setTeams([0,0]);setPoint(undefined)
    request<{questions:Question[]}>('watch/arcade/'+format).then(r=>{if(live)setQuestions(r.questions)}).catch(e=>{
      if(!live)return
      if(e instanceof ApiError&&e.status===403)expired()
      else setError(errorMessage(e))
    })
    return ()=>{live=false}
  },[format])
  const total=questions?.length||0
  const question=questions?.[index]
  const done=Boolean(questions)&&index>=total
  const revealed=picked!==undefined
  const right=revealed&&picked===question?.answer
  const score=results.filter(Boolean).length
  const teamPlay=classroom&&menu.teams
  useEffect(()=>{
    if(!questions)return
    const focus=root.current?.querySelector<HTMLElement>(revealed||done?'.game-next':'.game-choices button')
    focus?.focus({preventScroll:true})
    if(menu.read_aloud&&question&&!revealed&&format!=='memory')say(question.prompt+'. '+(question.fact&&format==='quiz'?question.fact+'. ':'')+question.choices.join(', or '))
    if(done&&menu.sound)play(sounds.fanfare,.14)
  },[questions,index,revealed,done])
  function pick(choice:number){
    if(revealed||!question)return
    setPicked(choice)
    const ok=choice===question.answer
    setResults([...results,ok])
    if(menu.sound)play(ok?sounds.right:sounds.wrong)
    if(menu.read_aloud)say(ok&&!teamPlay?'Right!':'The answer is '+question.choices[question.answer])
  }
  function next(){
    if(point!==undefined)setTeams(teams.map((n,i)=>i===point?n+1:n))
    setPicked(undefined);setPoint(undefined);setIndex(index+1)
  }
  const mood:Mood=done?(teamPlay||score*2>=total?'cheer':'happy'):!revealed?'think':teamPlay||right?'happy':'oops'
  const answer=question?question.choices[question.answer]:''
  const bubble=!question?'':!revealed?(index+1===total?'Last one! ':'Question '+(index+1)+'! ')+nudges[index%nudges.length]
    :teamPlay?'The answer is '+answer+'!':right?'Right! '+cheers[index%cheers.length]:'Not quite! The answer is '+answer+'.'
  const learn=question?.learn&&question.learn!==question.prompt?question.learn:''
  const stars=starsFor(score,total)
  const winner=teams[0]===teams[1]?'It\'s a tie!':(teams[0]>teams[1]?'Team A':'Team B')+' wins!'
  return <section className={'game game-'+format+(done?' game-done':'')} aria-labelledby="game-title" ref={root}>
    <div className="game-top">
      <button className="game-close" aria-label={'Close '+name} onClick={close}>←</button>
      <h1 id="game-title">{name}</h1>
      {questions&&<ol className="game-progress" aria-label={done?'Round complete':format==='memory'?'Match the pairs':'Question '+Math.min(index+1,total)+' of '+total}>
        {questions.map((_,i)=><li key={i} className={i===index&&!done?'now':i<results.length?(results[i]?'right':'missed'):''}>
          <Star on={Boolean(results[i])}/>
        </li>)}
      </ol>}
    </div>
    {error&&<p role="alert">{error}</p>}
    {!questions&&!error&&<p role="status">Getting questions…</p>}
    {format==='memory'&&questions&&!done&&<MemoryBoard pairs={questions.map(q=>({name:q.prompt,src:pictureSrc(q),credit:q.credit||''}))} sound={menu.sound}
      onMatch={(ok,word)=>{if(menu.sound)play(ok?sounds.right:sounds.wrong);if(menu.read_aloud)say(word)}}
      onFinish={misses=>{const n=questions.length;setResults(questions.map((_,i)=>i<n-Math.min(n,misses)));setIndex(n)}}/>}
    {question&&format!=='memory'&&<div className="game-stage">
      <div className="game-host">
        <ArtPlaceholder spot="game-host" label="Game host" state={mood}/>
        <p className={'bubble'+(revealed?(right||teamPlay?' good':' oops'):'')} role="status">{bubble}</p>
      </div>
      <div className="game-board">
        <p className="step-count">Question {index+1} of {total}</p>
        <div className="game-card">
          {question.picture&&<figure className="game-picture"><img src={pictureSrc(question)} alt="The picture to name"/><figcaption>{question.credit}</figcaption></figure>}
          <p className="game-prompt">{question.prompt}</p>
          {question.fact&&format==='quiz'&&<p className="game-fact">{question.fact}</p>}
        </div>
        <div className="game-choices" role="group" aria-label="Answers">
          {question.choices.map((choice,i)=><button key={choice} aria-pressed={picked===i}
            className={'choice-'+i+' '+(revealed?(i===question.answer?'right':picked===i?'wrong':'faded'):'')}
            aria-disabled={revealed} onClick={()=>pick(i)}>
            {format!=='truefalse'&&<span className="letter" aria-hidden="true">{letters[i]}</span>}<span>{choice}</span>
          </button>)}
        </div>
        {revealed&&<div className="game-learn">
          {learn&&<p><strong>Did you know?</strong> {learn}</p>}
          <small>Source: {question.source}</small>
        </div>}
        {teamPlay&&revealed&&<div className="game-teams" role="group" aria-label="Which team got it">
          {['Team A','Team B'].map((team,i)=><button key={team} aria-pressed={point===i} onClick={()=>setPoint(point===i?undefined:i)}>{team} got it</button>)}
        </div>}
        {revealed&&<button className="game-next" onClick={next}>{index+1<total?'Next question':'See my score'}</button>}
      </div>
    </div>}
    {done&&<div className="game-end">
      <div className="confetti" aria-hidden="true">{Array.from({length:24},(_,i)=><i key={i} style={{'--i':i} as React.CSSProperties}/>)}</div>
      <p className="end-banner">Round complete!</p>
      <div className="end-hero">
        <ArtPlaceholder spot="game-host" label="Game host" state="cheer"/>
        <div className="end-score">
          {teamPlay?<>
            <h2>Team A {teams[0]} · Team B {teams[1]}</h2>
            <p className="rank">{winner}</p>
          </>:<>
            <div className="end-stars" role="img" aria-label={stars+' of 3 stars'}>{[0,1,2].map(i=><Star key={i} on={i<stars} className={'pop-'+i}/>)}</div>
            <p className="rank">{ranks[Math.round(score/total*5)]}</p>
            <h2>{format==='memory'?'You matched all '+total+' pairs':'You got '+score+' of '+total}</h2>
          </>}
        </div>
      </div>
      <div className="end-actions">
        <button className="game-next" onClick={close}>Back to videos</button>
      </div>
    </div>}
  </section>
}
