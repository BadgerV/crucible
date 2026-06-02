export interface LabObjective {
  id: string
  text: string
}

export interface LabEnvironment {
  id: string
  slug: string
  name: string
  topic: string
  difficulty: 'junior' | 'mid' | 'senior' | 'staff'
  sessionType: 'terminal' | 'written'
  description: string
  objectives: LabObjective[]
  hintCount: number
  isAvailable: boolean
}

export interface LabCommand {
  input: string
  seqNum: number
  at: string
}

export interface ConceptNote {
  concept: string
  why: string
}

export interface LabFeedback {
  score: number
  maxScore: number
  whatWasGood: string[]
  whatWasMissing: string[]
  idealApproach: string
  keyCommands: string[]
  conceptsToReview: ConceptNote[]
  hintsUsed: number
  scorePenalty: number
}

export interface LabSession {
  id: string
  environmentId: string
  status: 'active' | 'completed' | 'abandoned'
  sessionType: 'terminal' | 'written'
  commands: LabCommand[]
  writtenAnswer?: string
  hintsUsed: number
  score?: number
  maxScore: number
  feedback?: LabFeedback
  startedAt: string
  endedAt?: string
}

export interface StartSessionResponse {
  session: LabSession
  environment: LabEnvironment
}

