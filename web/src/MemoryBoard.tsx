import {useEffect,useMemo,useRef,useState} from 'react'

type Pair={name:string;src:string;credit:string}
type Card={pair:number;kind:'picture'|'name'}

// Memory Match: each picture matches the card with its name. Two cards that
// don't match stay face up until the next press, so there's no timer to beat.
export default function MemoryBoard({pairs,onMatch,onFinish}:{pairs:Pair[];sound:boolean;onMatch:(ok:boolean,word:string)=>void;onFinish:(misses:number)=>void}){
  const cards=useMemo(()=>{
    const all:Card[]=pairs.flatMap((_,i)=>[{pair:i,kind:'picture'},{pair:i,kind:'name'}] as Card[])
    for(let i=all.length-1;i>0;i--){const j=Math.floor(Math.random()*(i+1));[all[i],all[j]]=[all[j],all[i]]}
    return all
  },[pairs])
  const [open,setOpen]=useState<number[]>([])
  const [matched,setMatched]=useState<number[]>([])
  const [misses,setMisses]=useState(0)
  const [status,setStatus]=useState('Find each picture and its name.')
  const grid=useRef<HTMLDivElement>(null)
  const finished=matched.length===pairs.length
  const columns=cards.length>6?4:3
  useEffect(()=>{grid.current?.querySelector<HTMLElement>('button')?.focus({preventScroll:true})},[])
  useEffect(()=>{if(finished)grid.current?.parentElement?.querySelector<HTMLElement>('.game-next')?.focus({preventScroll:true})},[finished])
  function press(i:number){
    const card=cards[i]
    if(matched.includes(card.pair))return
    const showing=open.length===2?[]:open
    if(showing.includes(i))return
    if(showing.length===0){setOpen([i]);setStatus(card.kind==='name'?pairs[card.pair].name+'. Now find its picture.':'A picture. Now find its name.');return}
    const first=cards[showing[0]]
    if(first.pair===card.pair&&first.kind!==card.kind){
      setMatched([...matched,card.pair]);setOpen([])
      const word=pairs[card.pair].name
      setStatus('A match! '+word+'.');onMatch(true,'A match! '+word)
    }else{
      setOpen([showing[0],i]);setMisses(misses+1)
      setStatus('Not a match. Try another card.');onMatch(false,'Not a match')
    }
  }
  function move(e:React.KeyboardEvent,i:number){
    const step={ArrowLeft:-1,ArrowRight:1,ArrowUp:-columns,ArrowDown:columns}[e.key]
    if(!step)return
    const next=i+step
    if(next<0||next>=cards.length)return
    e.preventDefault();e.stopPropagation()
    grid.current?.querySelectorAll<HTMLElement>('button')[next]?.focus()
  }
  return <div className="memory">
    <p className="bubble" role="status">{finished?'You found them all!':status}</p>
    <div className="memory-grid" ref={grid} style={{'--columns':columns} as React.CSSProperties} role="group" aria-label="Cards">
      {cards.map((card,i)=>{
        const pair=pairs[card.pair],done=matched.includes(card.pair),up=done||open.includes(i)
        const label=!up?'Card '+(i+1)+', face down':(done?'Matched: ':'')+(card.kind==='name'?pair.name:'picture of '+(done?pair.name:'something'))
        return <button key={i} className={'memory-card'+(up?' up':'')+(done?' matched':'')} aria-label={label} aria-disabled={done} onClick={()=>press(i)} onKeyDown={e=>move(e,i)}>
          {up?(card.kind==='picture'?<img src={pair.src} alt="" draggable={false}/>:<span>{pair.name}</span>):<span aria-hidden="true">?</span>}
        </button>
      })}
    </div>
    {finished&&<button className="game-next" onClick={()=>onFinish(misses)}>See my score</button>}
    <small className="memory-credits">Pictures: {[...new Set(pairs.map(p=>p.credit))].join('; ')}</small>
  </div>
}
