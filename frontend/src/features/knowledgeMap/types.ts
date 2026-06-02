export type SkillType = 'CMD' | 'CONCEPT' | 'PATTERN' | 'JUDGMENT' | 'COMM'
export type SkillState = 'blind' | 'shaky' | 'solid'
export type SessionType = 'Terminal' | 'Written'

export interface SkillStateData {
  state: SkillState
  demonstratedLevel: number
  correctCount: number
  totalCount: number
  activityTypes: string[]
  underPressure: boolean
  interviewReady: boolean
}

export interface SkillLevel {
  level: number
  description: string
}

export interface Skill {
  id: string
  slug: string
  name: string
  description: string
  skillType: SkillType
  sessionType: SessionType
  maxLevel: number
  sortOrder: number
  levels: SkillLevel[]
  state?: SkillStateData | null
}

export interface Category {
  id: string
  slug: string
  name: string
  description: string
  sortOrder: number
  skills: Skill[]
}

export interface Domain {
  id: string
  slug: string
  name: string
  description: string
  sortOrder: number
  categories: Category[]
}

export interface ActiveMap {
  id: string
  slug: string
  name: string
  description: string
  mapType: string
  isActive: boolean
  domains: Domain[]
}

export interface MapSummary {
  totalSkills: number
  solidCount: number
  shakyCount: number
  blindCount: number
  interviewReadyCount: number
  progressPercent: number
}

export function computeMapSummary(activeMap: ActiveMap): MapSummary {
  let totalSkills = 0
  let solidCount = 0
  let shakyCount = 0
  let blindCount = 0
  let interviewReadyCount = 0

  for (const domain of activeMap.domains) {
    for (const category of domain.categories) {
      for (const skill of category.skills) {
        totalSkills++
        const state = skill.state?.state ?? 'blind'
        if (state === 'solid') solidCount++
        else if (state === 'shaky') shakyCount++
        else blindCount++

        if (skill.state?.interviewReady) interviewReadyCount++
      }
    }
  }

  const progressPercent = totalSkills > 0
    ? Math.round(((solidCount + shakyCount) / totalSkills) * 100)
    : 0

  return {
    totalSkills,
    solidCount,
    shakyCount,
    blindCount,
    interviewReadyCount,
    progressPercent,
  }
}
