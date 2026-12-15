// Telly, FamilyTV's own game host: a little TV with arms. Purely decorative.
export type Mood='idle'|'think'|'happy'|'oops'|'cheer'
export default function Telly({mood='idle',className=''}:{mood?:Mood;className?:string}){
  const up=mood==='cheer'||mood==='happy'
  return <svg className={'telly telly-'+mood+' '+className} viewBox="0 0 160 170" aria-hidden="true" focusable="false">
    <g className="telly-antenna" stroke="var(--ink)" strokeWidth="5" strokeLinecap="round">
      <line x1="80" y1="34" x2="58" y2="8"/><line x1="80" y1="34" x2="104" y2="10"/>
      <circle cx="58" cy="8" r="6" fill="var(--accent)"/><circle cx="104" cy="10" r="6" fill="#ff8fb1"/>
    </g>
    <g stroke="var(--ink)" strokeWidth="6" strokeLinecap="round" fill="none" className="telly-arms">
      {up?<><path d="M22 92 Q8 70 12 48"/><path d="M138 92 Q152 70 148 48"/></>
        :mood==='think'?<><path d="M22 96 Q6 110 18 126"/><path d="M138 96 Q156 84 120 78"/></>
        :<><path d="M22 96 Q6 112 14 132"/><path d="M138 96 Q154 112 146 132"/></>}
    </g>
    <rect x="18" y="34" width="124" height="104" rx="26" fill="var(--grape)" stroke="var(--ink)" strokeWidth="5"/>
    <rect x="32" y="48" width="96" height="76" rx="16" fill="#e9f7ff" stroke="var(--ink)" strokeWidth="4"/>
    <circle cx="132" cy="58" r="3" fill="var(--accent)"/>
    <g className="telly-face" stroke="var(--ink)" strokeWidth="5" strokeLinecap="round" fill="none">
      {mood==='cheer'?<><path d="M52 80 l8 -8 l8 8"/><path d="M92 80 l8 -8 l8 8"/></>
        :mood==='happy'?<><path d="M52 78 q8 -9 16 0"/><path d="M92 78 q8 -9 16 0"/></>
        :mood==='think'?<><circle cx="62" cy="74" r="3" fill="var(--ink)"/><circle cx="102" cy="74" r="3" fill="var(--ink)"/></>
        :<><circle cx="60" cy="78" r="4" fill="var(--ink)"/><circle cx="100" cy="78" r="4" fill="var(--ink)"/></>}
      {mood==='oops'?<path d="M62 106 q6 -6 12 0 q6 6 12 0 q4 -4 8 0"/>
        :mood==='think'?<circle cx="84" cy="104" r="5"/>
        :up?<path d="M58 96 q22 26 44 0 z" fill="#ff8fb1"/>
        :<path d="M62 100 q18 12 36 0"/>}
    </g>
    <rect x="44" y="138" width="14" height="22" rx="5" fill="var(--ink)"/><rect x="102" y="138" width="14" height="22" rx="5" fill="var(--ink)"/>
  </svg>
}
