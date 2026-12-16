export type Purpose=''|'home'|'classroom'

export const purposeChoices:[Exclude<Purpose,''>,string,string][]=[
  ['home','At home','For my own children. Each child gets a profile with their own videos and limits.'],
  ['classroom','In a classroom','For a class. You set up classes, so students don’t need their own profiles.'],
]
