export interface ReviewItem {
  id: string
  skillId: string
  skillName: string
  skillType: string
  domainName: string
  urgency: 'high' | 'medium' | 'low'
  note: string
  dueAt: string
}
