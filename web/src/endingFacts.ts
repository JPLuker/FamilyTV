// The server sends a small sample of facts with each catalog, filtered for the
// profile's topic and grade, so the ending still shows a fact after the
// session has closed and the viewer can no longer ask the server.
export type Fact={id:string;text:string;subject:string;source:string;url?:string}
export function chooseFact(choices:Fact[]){
  let previous=''
  try{previous=sessionStorage.getItem('familytv-last-fact')||''}catch{/* Storage is optional on TV. */}
  const pool=choices.filter(f=>f.text!==previous)
  const fact=pool[Math.floor(Math.random()*pool.length)]||choices[0]
  if(fact)try{sessionStorage.setItem('familytv-last-fact',fact.text)}catch{/* Offline sign-off still works. */}
  return fact
}
