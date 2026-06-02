import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'
import { useReviewQueueQuery, useResolveReviewMutation, useSnoozeReviewMutation } from '../queries'
import { Button, Badge, PageHead, EmptyState, Callout } from '@/components/ui'

const URGENCY_BADGE: Record<string, string> = {
  high: 'fail', medium: 'warning', low: 'muted',
}

const URGENCY_LABEL: Record<string, string> = {
  high: 'Urgent', medium: 'Review soon', low: 'Low priority',
}

export function ReviewQueueScreen() {
  const { data: items, isLoading } = useReviewQueueQuery()
  const resolveMutation = useResolveReviewMutation()
  const snoozeMutation = useSnoozeReviewMutation()

  if (isLoading) {
    return (
      <div className="fl-content fl-fade" style={{
        display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: 400,
      }}>
        <div className="fl-spinner" style={{ width: 24, height: 24 }} />
      </div>
    )
  }

  return (
    <div className="fl-content fl-fade">
      <PageHead
        eyebrow="Retention"
        title="Review Queue"
        sub="Skills you've encountered but haven't practiced recently. Review them before they fade."
      />

      <Callout kind="info" label="How spaced repetition works">
        Skills you've demonstrated correctly enter the review queue after 7 days without practice.
        Skills that degrade after prior correct use are flagged as urgent.
      </Callout>

      <div style={{ marginTop: 20 }}>
        {!items || items.length === 0 ? (
          <EmptyState
            title="Nothing to review right now"
            action={<Button variant="primary" onClick={() => navigate(PATHS.LAB)}>Go to Lab</Button>}
          >
            Keep practicing. The queue fills when skills need reinforcement.
          </EmptyState>
        ) : (
          <div className="col gap-3">
            {items.map((item) => (
              <div key={item.id} className="fl-card" style={{ padding: '20px 24px' }}>
                <div className="row between center" style={{ marginBottom: 10 }}>
                  <div className="row center gap-3">
                    <div style={{
                      width: 9, height: 9, borderRadius: '50%', flexShrink: 0,
                      background: item.urgency === 'high' ? 'var(--fail)' :
                                  item.urgency === 'medium' ? 'var(--warning)' : 'var(--muted)',
                    }} />
                    <span style={{
                      fontFamily: 'var(--font-ui)', fontWeight: 600,
                      color: 'var(--heading)', fontSize: 15,
                    }}>
                      {item.skillName}
                    </span>
                    <Badge variant="default">{item.domainName}</Badge>
                    <Badge variant={(URGENCY_BADGE[item.urgency] ?? 'muted') as any}>
                      {URGENCY_LABEL[item.urgency] ?? item.urgency}
                    </Badge>
                  </div>
                  <div className="row gap-2">
                    <Button
                      variant="secondary" size="sm"
                      onClick={() => navigate(PATHS.LAB)}
                    >
                      Practice in Lab
                    </Button>
                    <Button
                      variant="ghost" size="sm"
                      onClick={() => navigate(`${PATHS.SKILL_DETAIL.replace(':id', item.skillId)}`)}
                    >
                      View Skill
                    </Button>
                    <Button
                      variant="ghost" size="sm"
                      loading={snoozeMutation.isPending}
                      onClick={() => snoozeMutation.mutate(item.id)}
                    >
                      Snooze 3d
                    </Button>
                    <Button
                      variant="primary" size="sm"
                      loading={resolveMutation.isPending}
                      onClick={() => resolveMutation.mutate(item.id)}
                    >
                      Mark Reviewed
                    </Button>
                  </div>
                </div>
                <p className="t-small" style={{ color: 'var(--body)', lineHeight: 1.5 }}>
                  {item.note}
                </p>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
