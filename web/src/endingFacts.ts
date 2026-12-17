// The server sends a small sample of facts with each catalog, filtered for the
// profile's topic and grade, so the ending still shows a fact after the
// session has closed and the viewer can no longer ask the server.
export type Fact={id:string;text:string;subject:string;source:string;url?:string;picture?:{shows:string;credit:string;license:string;version:string}}
export function chooseFact(choices:Fact[]){
  let previous=''
  try{previous=sessionStorage.getItem('montessori-last-fact')||''}catch{/* Storage is optional on TV. */}
  const pool=choices.filter(f=>f.text!==previous)
  const fact=pool[Math.floor(Math.random()*pool.length)]||choices[0]
  if(fact)try{sessionStorage.setItem('montessori-last-fact',fact.text)}catch{/* Offline sign-off still works. */}
  return fact
}

// A fact's picture as the child's screen loads it, with its credit.
export function factPicture(f:Fact){
  return f.picture?{src:'/api/watch/facts/'+encodeURIComponent(f.id)+'/picture?v='+f.picture.version,alt:f.picture.shows,credit:f.picture.credit+' · '+f.picture.license}:undefined
}
