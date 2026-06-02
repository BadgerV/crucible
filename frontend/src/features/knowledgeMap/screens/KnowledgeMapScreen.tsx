import { useState } from 'react'
import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'
import { useActiveMapQuery } from '../queries'
import { computeMapSummary } from '../types'
import { Button, Badge, PageHead, EmptyState } from '@/components/ui'
import type { Skill } from '../types'

type FilterState = 'all' | 'blind' | 'shaky' | 'solid' | 'ready'

const STATE_BORDER: Record<string, string> = {
  blind: 'var(--fail)',
  shaky: 'var(--warning)',
  solid: 'var(--pass)',
}

const TYPE_BADGE: Record<string, string> = {
  CMD: 'steel', CONCEPT: 'default', PATTERN: 'warning',
  JUDGMENT: 'info', COMM: 'muted',
}

function SkillCard({ skill, onClick }: { skill: Skill; onClick: () => void }) {
  const st = skill.state
  const stateVal = st?.state ?? 'blind'
  const border = STATE_BORDER[stateVal] ?? 'var(--border)'
  return (
    <button
      onClick={onClick}
      style={{
        display: 'flex', flexDirection: 'column', padding: '14px 16px',
        background: 'var(--elevated)', border: '1px solid var(--border)',
        borderLeft: `3px solid ${border}`, borderRadius: 'var(--r-card)',
        cursor: 'pointer', textAlign: 'left', width: '100%',
        transition: 'all 180ms var(--ease)',
      }}
      onMouseEnter={(e) => { (e.currentTarget as HTMLElement).style.borderColor = 'var(--border-2)' }}
      onMouseLeave={(e) => { (e.currentTarget as HTMLElement).style.borderColor = 'var(--border)' }}
    >
      <div className="row between center" style={{ marginBottom: 6 }}>
        <span style={{
          fontFamily: 'var(--font-mono)', fontWeight: 500,
          color: 'var(--heading)', fontSize: 14,
        }}>
          {skill.name}
        </span>
        <Badge variant={(TYPE_BADGE[skill.skillType] ?? 'default') as any}>
          {skill.skillType}
        </Badge>
      </div>
      <p className="t-small" style={{
        color: 'var(--body)', lineHeight: 1.4, marginBottom: 8,
        display: '-webkit-box', WebkitLineClamp: 2,
        WebkitBoxOrient: 'vertical', overflow: 'hidden',
      }}>
        {skill.levels?.[0]?.description ?? ''}
      </p>
      <div className="row between center">
        <span className="t-small mono" style={{ fontSize: 11 }}>
          {stateVal === 'blind'
            ? 'Never used'
            : `Last seen: ${st!.correctCount} correct use${st!.correctCount !== 1 ? 's' : ''}`}
        </span>
        {st?.interviewReady && (
          <Badge variant="pass">Interview ready</Badge>
        )}
      </div>
    </button>
  )
}

export function KnowledgeMapScreen() {
  const [filter, setFilter] = useState<FilterState>('all')
  const { data: activeMap, isLoading } = useActiveMapQuery()

  if (isLoading) {
    return (
      <div className="fl-content fl-fade" style={{
        display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: 400,
      }}>
        <div className="fl-spinner" style={{ width: 24, height: 24 }} />
      </div>
    )
  }

  if (!activeMap) {
    return (
      <div className="fl-content fl-fade">
        <PageHead eyebrow="What you know" title="Knowledge Map" />
        <EmptyState
          title="No competency map loaded"
          action={<Button variant="primary" onClick={() => navigate(PATHS.TRACKS)}>Browse Tracks</Button>}
        >
          Enroll in a track to see your skill map.
        </EmptyState>
      </div>
    )
  }

  const summary = computeMapSummary(activeMap)

  // Collect all skills across all domains/categories
  const allSkills: Array<{ skill: Skill; domainName: string; categoryName: string }> = []
  for (const domain of activeMap.domains) {
    for (const cat of domain.categories) {
      for (const skill of cat.skills) {
        allSkills.push({ skill, domainName: domain.name, categoryName: cat.name })
      }
    }
  }

  // Apply filter
  const filtered = allSkills.filter(({ skill }) => {
    const st = skill.state
    switch (filter) {
      case 'blind':  return st?.state === 'blind'
      case 'shaky':  return st?.state === 'shaky'
      case 'solid':  return st?.state === 'solid'
      case 'ready':  return st?.interviewReady ?? false
      default:       return true
    }
  })

  return (
    <div className="fl-content fl-fade">
      <PageHead
        eyebrow="What you know"
        title="Knowledge Map"
        sub="Every skill in your active curriculum, tracked by demonstrated mastery."
      />

      {/* Summary stats */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4,1fr)', gap: 12, marginBottom: 24 }}>
        <div className="fl-stat">
          <div className="cap">Solid</div>
          <div className="val" style={{ color: 'var(--pass)' }}>{summary.solidCount}</div>
          <div className="sub">demonstrated</div>
        </div>
        <div className="fl-stat">
          <div className="cap">Shaky</div>
          <div className="val" style={{ color: 'var(--warning)' }}>{summary.shakyCount}</div>
          <div className="sub">needs reps</div>
        </div>
        <div className="fl-stat">
          <div className="cap">Blind spots</div>
          <div className="val" style={{ color: 'var(--fail)' }}>{summary.blindCount}</div>
          <div className="sub">never touched</div>
        </div>
        <div className="fl-stat">
          <div className="cap">Interview ready</div>
          <div className="val" style={{ color: 'var(--ember-400)' }}>{summary.interviewReadyCount}</div>
          <div className="sub">of {summary.totalSkills}</div>
        </div>
      </div>

      {/* Filter tabs */}
      <div className="lab-tabs" style={{ marginBottom: 24 }}>
        {(['all', 'blind', 'shaky', 'solid', 'ready'] as FilterState[]).map((f) => (
          <button
            key={f}
            className={'lab-tab' + (filter === f ? ' active' : '')}
            onClick={() => setFilter(f)}
          >
            {f === 'all' ? 'All' : f === 'blind' ? 'Blind spots' : f === 'ready' ? 'Interview Ready' :
              f.charAt(0).toUpperCase() + f.slice(1)}
            {f !== 'all' && (
              <span style={{
                marginLeft: 6, fontSize: 10, opacity: 0.7,
                fontFamily: 'var(--font-mono)',
              }}>
                {f === 'blind' ? summary.blindCount :
                 f === 'shaky' ? summary.shakyCount :
                 f === 'solid' ? summary.solidCount :
                 summary.interviewReadyCount}
              </span>
            )}
          </button>
        ))}
      </div>

      {/* Legend */}
      <div className="row center gap-4" style={{ marginBottom: 24 }}>
        {[
          { color: 'var(--pass)', label: 'Solid' },
          { color: 'var(--warning)', label: 'Shaky' },
          { color: 'var(--fail)', label: 'Blind spot' },
        ].map(({ color, label }) => (
          <div key={label} className="row center gap-2">
            <div style={{ width: 10, height: 10, borderRadius: 2, background: color }} />
            <span className="t-small">{label}</span>
          </div>
        ))}
      </div>

      {/* Domain sections */}
      {filter === 'all' ? (
        activeMap.domains.map((domain) => (
          <section key={domain.id} style={{ marginBottom: 32 }}>
            <div className="row center gap-3" style={{ marginBottom: 16 }}>
              <span className="t-label">{domain.name}</span>
              <span className="t-small" style={{ color: 'var(--muted)' }}>
                {domain.categories.reduce((n, c) => n + c.skills.length, 0)} skills
              </span>
            </div>
            {domain.categories.map((cat) => (
              <div key={cat.id} style={{ marginBottom: 20 }}>
                <div className="t-small" style={{ color: 'var(--muted)', marginBottom: 10, fontWeight: 600 }}>
                  {cat.name}
                </div>
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3,1fr)', gap: 10 }}>
                  {cat.skills.map((skill) => (
                    <SkillCard
                      key={skill.id}
                      skill={skill}
                      onClick={() => navigate(`${PATHS.SKILL_DETAIL.replace(':id', skill.id)}`)}
                    />
                  ))}
                </div>
              </div>
            ))}
          </section>
        ))
      ) : (
        <div>
          {filtered.length === 0 ? (
            <EmptyState title={`No ${filter === 'ready' ? 'interview-ready' : filter} skills`}>
              {filter === 'blind'
                ? 'Complete lab sessions to start building your skill map.'
                : filter === 'ready'
                ? 'Skills become interview-ready after 3+ correct demonstrations across different contexts under evaluation.'
                : 'Keep practicing to move skills from blind to shaky to solid.'}
            </EmptyState>
          ) : (
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3,1fr)', gap: 10 }}>
              {filtered.map(({ skill }) => (
                <SkillCard
                  key={skill.id}
                  skill={skill}
                  onClick={() => navigate(`${PATHS.SKILL_DETAIL.replace(':id', skill.id)}`)}
                />
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
