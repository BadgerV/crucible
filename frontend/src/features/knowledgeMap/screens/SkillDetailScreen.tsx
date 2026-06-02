import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'
import { useSkillQuery } from '../queries'
import { Button, Badge, Callout } from '@/components/ui'

export function SkillDetailScreen({ skillId }: { skillId: string }) {
  const { data, isLoading } = useSkillQuery(skillId)

  if (isLoading) {
    return (
      <div className="fl-content fl-fade" style={{
        display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: 400,
      }}>
        <div className="fl-spinner" style={{ width: 24, height: 24 }} />
      </div>
    )
  }

  if (!data) {
    return (
      <div className="fl-content fl-fade">
        <p className="t-body" style={{ color: 'var(--muted)' }}>Skill not found.</p>
      </div>
    )
  }

  const skill = data.skill
  const st = data.state ?? {
    state: 'blind' as const,
    demonstratedLevel: 0,
    correctCount: 0,
    totalCount: 0,
    activityTypes: [],
    underPressure: false,
    interviewReady: false,
  }

  return (
    <div className="fl-content fl-fade">
      {/* Back */}
      <button
        className="fl-btn fl-btn--ghost fl-btn--sm"
        onClick={() => navigate(PATHS.KNOWLEDGE_MAP)}
        style={{ marginBottom: 20 }}
      >
        ← Back to Knowledge Map
      </button>

      {/* Hero */}
      <div className="fl-card" style={{ padding: 28, marginBottom: 16 }}>
        <div className="row center gap-3" style={{ marginBottom: 14 }}>
          <Badge variant="steel">{skill.skillType}</Badge>
          <Badge variant={
            st.state === 'solid' ? 'pass' :
            st.state === 'shaky' ? 'warning' : 'fail'
          }>
            {st.state.charAt(0).toUpperCase() + st.state.slice(1)}
          </Badge>
          {st.interviewReady && <Badge variant="pass">Interview Ready</Badge>}
        </div>
        <h1 className="t-h1" style={{ marginBottom: 12 }}>{skill.name}</h1>
        {skill.levels?.[0] && (
          <p className="t-body" style={{ color: 'var(--body)' }}>
            {skill.levels[0].description}
          </p>
        )}
      </div>

      {/* Depth levels */}
      {(skill.levels ?? []).length > 0 && (
        <div className="fl-card" style={{ padding: 24, marginBottom: 16 }}>
          <h3 className="t-h3" style={{ marginBottom: 16 }}>Depth Levels</h3>
          <div className="col gap-3">
            {(skill.levels ?? []).map((level) => {
              const reached = st.demonstratedLevel >= level.level
              return (
                <div key={level.level} className="row gap-3" style={{ alignItems: 'flex-start' }}>
                  <div style={{
                    width: 28, height: 28, borderRadius: '50%', flexShrink: 0,
                    display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
                    fontFamily: 'var(--font-mono)', fontSize: 12, fontWeight: 700,
                    background: reached ? 'var(--ember-500)' : 'var(--float)',
                    border: reached ? 'none' : '1.5px solid var(--border-2)',
                    color: reached ? '#1a0e02' : 'var(--muted)',
                  }}>
                    {level.level}
                  </div>
                  <div>
                    <div style={{
                      fontFamily: 'var(--font-ui)', fontWeight: 600, fontSize: 14,
                      color: reached ? 'var(--heading)' : 'var(--muted)', marginBottom: 2,
                    }}>
                      Level {level.level}
                    </div>
                    <p className="t-small" style={{ color: reached ? 'var(--body)' : 'var(--muted)' }}>
                      {level.description}
                    </p>
                  </div>
                </div>
              )
            })}
          </div>
        </div>
      )}

      {/* Your history */}
      <div className="fl-card" style={{ padding: 24, marginBottom: 16 }}>
        <h3 className="t-h3" style={{ marginBottom: 14 }}>Your Progress</h3>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3,1fr)', gap: 12 }}>
          <div className="fl-stat">
            <div className="cap">Correct uses</div>
            <div className="val">{st.correctCount}</div>
          </div>
          <div className="fl-stat">
            <div className="cap">Activity types</div>
            <div className="val">{st.activityTypes?.length ?? 0}</div>
            <div className="sub">{(st.activityTypes ?? []).join(', ') || 'none yet'}</div>
          </div>
          <div className="fl-stat">
            <div className="cap">Under pressure</div>
            <div className="val" style={{ color: st.underPressure ? 'var(--pass)' : 'var(--muted)' }}>
              {st.underPressure ? 'Yes' : 'No'}
            </div>
          </div>
        </div>

        {!st.interviewReady && (
          <div style={{ marginTop: 16 }}>
            <Callout kind="info" label="Interview Ready Requires">
              3+ correct demonstrations · 2+ activity types · at least 1 under time pressure
            </Callout>
          </div>
        )}
      </div>

      {/* CTA */}
      <div style={{ display: 'flex', gap: 12 }}>
        <Button variant="primary" onClick={() => navigate(PATHS.LAB)}>
          Practice in Lab
        </Button>
        <Button variant="secondary" onClick={() => navigate(PATHS.KNOWLEDGE_MAP)}>
          Back to Map
        </Button>
      </div>
    </div>
  )
}
