import type {Purpose} from './Purpose'

export type Setup={purpose:boolean;features:boolean;profiles:boolean;videos:boolean;approved:boolean;pin:boolean;screens:number}

// The eight parts of setup, in the order a parent thinks about them. Each part is one or more
// pages, and each page asks one question (see Onboarding.tsx). A classroom sets up classes instead of children.
export function setupSteps(purpose:Purpose){
  const classroom=purpose==='classroom'
  return ['Where will you use Montessori?','Create your parent account','Choose what Montessori does','Find your videos',
    classroom?'Add a class':'Add a child',classroom?'Choose what the class can watch':'Choose what they can watch',
    'Set a parent PIN',classroom?'Link the classroom screen':'Link a TV or tablet']
}
// Short names for the progress bar and the summary at the end.
export function stepNames(purpose:Purpose){
  const classroom=purpose==='classroom'
  return ['Where','Your account','Extras','Videos',classroom?'Classes':'Children','What they watch','Parent PIN',classroom?'Classroom screen':'TV']
}
export const stepCount=8
// The parent account step is always done: nobody reaches the guide without one.
export function stepDone(setup:Setup,index:number){
  return [setup.purpose,true,setup.features,setup.videos,setup.profiles,setup.approved,setup.pin,setup.screens>0][index]
}
export function firstOpenStep(setup:Setup){
  for(let i=0;i<stepCount;i++)if(!stepDone(setup,i))return i
  return stepCount
}
