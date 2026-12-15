// Subjects come from the parent's review, so the icon follows the subject's
// words and never a video's picture. Unfamiliar subjects get a plain star.
const subjects: [RegExp,string,string][] = [
  [/rocket|launch|spacecraft|astronaut/i,'🚀','space'],
  [/space|moon|planet|astronom|orbit|star|solar|galax/i,'🪐','space'],
  [/dinosaur|fossil|prehistor/i,'🦕','animal'],
  [/ocean|sea|whale|shark|fish|coral|reef/i,'🐠','water'],
  [/bird|owl|eagle/i,'🐦','animal'],
  [/bug|insect|butterfl|bee|spider/i,'🐞','animal'],
  [/animal|wildlife|\bpets?\b|zoo|farm|dog|\bcats?\b|horse/i,'🐾','animal'],
  [/plant|forest|tree|flower|garden|seed|leaf|leaves/i,'🌳','nature'],
  [/nature|earth|volcano|rock|mountain|geolog/i,'⛰️','nature'],
  [/weather|rain|snow|storm|cloud|climate|season/i,'🌦️','science'],
  [/music|song|\bsing|instrument|dance/i,'🎵','art'],
  [/\bart|draw|paint|craft|color|colour/i,'🎨','art'],
  [/cook|food|baking|bake|kitchen|recipe/i,'🍳','home'],
  [/sport|soccer|football|basketball|baseball|swim|exercise|yoga|\bmov(e|ing|ement)\b/i,'⚽','active'],
  [/body|health|feelings|emotion|kindness|manners|safety/i,'💛','home'],
  [/read|letter|alphabet|phonics|\bwords?\b|spelling|book|story|stories/i,'📖','reading'],
  [/histor|ancient|\bpast\b/i,'🏛️','history'],
  [/geograph|\bmaps?\b|countr|world|culture|travel/i,'🗺️','history'],
  [/\bcars?\b|truck|train|vehicle|plane|airplane|boat|transport|machine/i,'🚂','active'],
  [/computer|coding|\bcode\b|robot|\btech|engineer|build/i,'🤖','science'],
  [/number|math|count|shape|measure/i,'🔢','math'],
  [/science|experiment|physics|chemistry|magnet|\blight\b|sound/i,'🔬','science'],
]
export function topicIcon(subject:string){
  const match=subjects.find(([pattern])=>pattern.test(subject))
  return {icon:match?.[1]||'✦',kind:match?.[2]||'other'}
}
export function TopicBadge({subject}:{subject:string}){
  const {icon,kind}=topicIcon(subject)
  return <span aria-hidden="true" className={'topic-art '+kind}>{icon}</span>
}
