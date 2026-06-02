export interface TrackSummary {
  id: string
  slug: string
  name: string
  description: string
  totalWeeks: number
  enrolled: boolean
  currentWeek?: number
  status?: 'active' | 'paused' | 'completed'
}

export interface WeekSummary {
  weekNumber: number
  title: string
  lessonsCompleted: number
  totalLessons: number
  quizTaken: boolean
  examTaken: boolean
  isCurrentWeek: boolean
  isLocked: boolean
}

export interface TrackDetail {
  id: string
  slug: string
  name: string
  description: string
  totalWeeks: number
  enrolled: boolean
  currentWeek: number
  weeks: WeekSummary[]
}

export interface LessonSummary {
  id: string
  lessonNumber: number
  title: string
  estimatedMinutes: number
  completed: boolean
  isCurrent: boolean
  isLocked: boolean
}

export interface CheckpointData {
  id: string
  orderIndex: number
  question: string
  questionType: 'mc' | 'written'
  options?: string[]
  answered: boolean
  answeredCorrectly: boolean
}

export interface LessonDetail {
  id: string
  lessonNumber: number
  title: string
  content: string
  estimatedMinutes: number
  checkpoints: CheckpointData[]
  completed: boolean
}

export interface WeekDetail {
  id: string
  weekNumber: number
  title: string
  lessons: LessonSummary[]
  quizTaken: boolean
  quizUnlocked: boolean
  examDay: string
}

export interface CheckpointAnswer {
  answer: string
}

export interface CheckpointResult {
  isCorrect: boolean
  explanation: string
  canContinue: boolean
}
