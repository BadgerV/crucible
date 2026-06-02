import { useState } from 'react'
import { useCurrentWeekQuery, useLessonQuery, useCompleteLessonMutation, useAnswerCheckpointMutation } from '@/features/tracks/queries'
import { useTracksQuery } from '@/features/tracks/queries'
import { navigate } from '@/core/routing/navigation'
import { PATHS } from '@/core/routing/paths'

type WorkshopState = 'list' | 'lesson' | 'checkpoint'

export function WorkshopScreen() {
  const { data: tracks } = useTracksQuery()
  const [activeTrackId] = useState<string | null>(null)
  const [activeLessonId, setActiveLessonId] = useState<string | null>(null)
  const [checkpointLessonId, setCheckpointLessonId] = useState<string | null>(null)
  const [checkpointId, setCheckpointId] = useState<string | null>(null)
  const [checkpointAnswer, setCheckpointAnswer] = useState('')
  const [checkpointResult, setCheckpointResult] = useState<{ isCorrect: boolean; explanation: string; canContinue: boolean } | null>(null)
  const [currentView, setCurrentView] = useState<WorkshopState>('list')

  const enrolledTrack = tracks?.find((t) => t.enrolled)
  const resolvedTrackId = activeTrackId || enrolledTrack?.id || null

  const { data: week } = useCurrentWeekQuery(resolvedTrackId)
  const { data: lesson } = useLessonQuery(activeLessonId)
  const completeLessonMutation = useCompleteLessonMutation()
  const answerCheckpointMutation = useAnswerCheckpointMutation()

  const handleOpenLesson = (lessonId: string) => {
    setActiveLessonId(lessonId)
    setCurrentView('lesson')
  }

  const handleBackToList = () => {
    setActiveLessonId(null)
    setCurrentView('list')
  }

  const handleCompleteLesson = (lessonId: string) => {
    completeLessonMutation.mutate(lessonId, {
      onSuccess: () => {
        handleBackToList()
      },
    })
  }

  const handleOpenCheckpoint = (cpId: string) => {
    setCheckpointId(cpId)
    setCheckpointAnswer('')
    setCheckpointResult(null)
    setCheckpointLessonId(activeLessonId)
    setCurrentView('checkpoint')
  }

  const handleSubmitCheckpoint = () => {
    if (!checkpointLessonId || !checkpointId) return
    answerCheckpointMutation.mutate(
      { lessonId: checkpointLessonId, checkpointId, answer: checkpointAnswer },
      {
        onSuccess: (data) => {
          setCheckpointResult(data)
        },
      },
    )
  }

  const handleCloseCheckpoint = () => {
    setCheckpointId(null)
    setCheckpointResult(null)
    setCheckpointAnswer('')
    setCurrentView('lesson')
  }

  // ——— LIST VIEW ———
  if (currentView === 'list') {
    return (
      <div className="fl-content">
        <h1 className="t-h1" style={{ marginBottom: '1.5rem' }}>Workshop</h1>

        {!resolvedTrackId && (
          <div className="fl-empty">
            <h2>No active track</h2>
            <p>Enroll in a track to start learning.</p>
            <button className="fl-btn fl-btn--primary" onClick={() => navigate(PATHS.TRACKS)}>
              Browse Tracks
            </button>
          </div>
        )}

        {resolvedTrackId && !week && (
          <div className="fl-empty">
            <p>Loading week…</p>
          </div>
        )}

        {week && (
          <section>
            {/* Week header */}
            <div className="fl-card" style={{ padding: '1.25rem', marginBottom: '1.5rem' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div>
                  <h2 style={{ fontSize: '1.125rem', fontWeight: 600 }}>{week.title}</h2>
                  <p style={{ fontSize: '0.875rem', color: 'var(--muted)' }}>
                    {week.lessons.filter((l) => l.completed).length}/{week.lessons.length} lessons completed
                  </p>
                </div>
                {week.quizUnlocked && (
                  <span className="fl-badge fl-badge--accent">Quiz ready</span>
                )}
              </div>
            </div>

            {/* Lesson list */}
            <div className="fl-card" style={{ padding: '0.75rem 0' }}>
              {week.lessons.map((lesson) => {
                const circleLabel = lesson.completed ? '✓' : lesson.isCurrent ? String(lesson.lessonNumber) : String(lesson.lessonNumber)
                return (
                  <div
                    key={lesson.id}
                    className={`fl-nav-item${lesson.isCurrent ? ' active' : ''}`}
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: 12,
                      padding: '0.75rem 1.25rem',
                      cursor: lesson.isLocked ? 'not-allowed' : 'pointer',
                      opacity: lesson.isLocked ? 0.4 : 1,
                    }}
                    onClick={() => !lesson.isLocked && handleOpenLesson(lesson.id)}
                  >
                    <div style={{
                      width: 28,
                      height: 28,
                      borderRadius: '50%',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      fontSize: '0.75rem',
                      fontWeight: 600,
                      background: lesson.completed ? 'var(--success)' : lesson.isCurrent ? 'var(--accent)' : 'var(--surface)',
                      color: '#fff',
                      flexShrink: 0,
                    }}>
                      {circleLabel}
                    </div>
                    <div style={{ flex: 1 }}>
                      <div style={{ fontWeight: lesson.isCurrent ? 600 : 400, fontSize: '0.875rem' }}>
                        {lesson.title}
                      </div>
                      <div style={{ fontSize: '0.75rem', color: 'var(--muted)' }}>
                        {lesson.estimatedMinutes} min
                      </div>
                    </div>
                    {lesson.completed && <span style={{ color: 'var(--success)', fontSize: '0.75rem' }}>Done</span>}
                  </div>
                )
              })}
            </div>

            {/* Weekly progress sidebar */}
            <div className="fl-card" style={{ padding: '1.25rem', marginTop: '1rem' }}>
              <div style={{ fontSize: '0.875rem', fontWeight: 600, marginBottom: '0.5rem' }}>
                Weekly Progress
              </div>
              <div style={{ height: 6, background: 'var(--border)', borderRadius: 3, overflow: 'hidden' }}>
                <div style={{
                  height: '100%',
                  width: `${week.lessons.length > 0 ? Math.round((week.lessons.filter(l => l.completed).length / week.lessons.length) * 100) : 0}%`,
                  background: 'var(--accent)',
                  borderRadius: 3,
                }} />
              </div>
            </div>
          </section>
        )}
      </div>
    )
  }

  // ——— LESSON VIEW ———
  if (currentView === 'lesson' && lesson) {
    const canComplete = lesson.checkpoints.every((cp) => cp.answered && cp.answeredCorrectly)

    return (
      <div className="fl-content">
        <button
          className="fl-btn fl-btn--ghost"
          onClick={handleBackToList}
          style={{ marginBottom: '1rem', fontSize: '0.875rem' }}
        >
          ← Back to week
        </button>

        <h1 className="t-h1" style={{ marginBottom: '1rem', fontSize: '1.5rem' }}>
          {lesson.title}
        </h1>

        {/* Markdown content renderer */}
        <div className="fl-card" style={{ padding: '1.5rem', marginBottom: '1rem', lineHeight: 1.7, fontSize: '0.9375rem' }}>
          <MarkdownContent content={lesson.content} />
        </div>

        {/* Checkpoints */}
        {lesson.checkpoints.length > 0 && (
          <div style={{ marginBottom: '1rem' }}>
            <h3 style={{ fontSize: '0.875rem', fontWeight: 600, color: 'var(--muted)', marginBottom: '0.5rem' }}>
              Checkpoints
            </h3>
            {lesson.checkpoints.map((cp) => {
              const cpResult = cp.answered ? (cp.answeredCorrectly ? 'Correct' : 'Incorrect') : 'Pending'
              return (
                <div key={cp.id} className="fl-card" style={{ padding: '1rem', marginBottom: '0.5rem', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <div>
                    <div style={{ fontSize: '0.875rem', fontWeight: 500 }}>
                      Checkpoint {cp.orderIndex}
                    </div>
                    <div style={{ fontSize: '0.75rem', color: 'var(--muted)' }}>
                      {cp.answered ? cpResult : 'Not answered'}
                    </div>
                  </div>
                  {!cp.answered && (
                    <button
                      className="fl-btn fl-btn--secondary"
                      onClick={() => handleOpenCheckpoint(cp.id)}
                    >
                      Answer
                    </button>
                  )}
                </div>
              )
            })}
          </div>
        )}

        {/* Complete lesson */}
        {canComplete && (
          <button
            className="fl-btn fl-btn--primary"
            style={{ width: '100%' }}
            onClick={() => handleCompleteLesson(lesson.id)}
            disabled={completeLessonMutation.isPending}
          >
            {completeLessonMutation.isPending ? 'Completing…' : 'Mark Lesson Complete'}
          </button>
        )}
      </div>
    )
  }

  // ——— CHECKPOINT MODAL ———
  if (currentView === 'checkpoint' && lesson) {
    const cp = lesson.checkpoints.find((c) => c.id === checkpointId)

    if (!cp) {
      return (
        <div className="fl-content">
          <div className="fl-empty">
            <p>Checkpoint not found.</p>
            <button className="fl-btn fl-btn--primary" onClick={handleCloseCheckpoint}>Back</button>
          </div>
        </div>
      )
    }

    return (
      <div className="fl-content">
        <div style={{ maxWidth: 600, margin: '2rem auto' }}>
          <div className="fl-card" style={{ padding: '1.5rem' }}>
            <h3 style={{ fontSize: '1.125rem', fontWeight: 600, marginBottom: '1rem' }}>
              Checkpoint {cp.orderIndex}
            </h3>

            <p style={{ marginBottom: '1.25rem', lineHeight: 1.6 }}>{cp.question}</p>

            {/* Multiple choice */}
            {cp.questionType === 'mc' && cp.options && (
              <div style={{ marginBottom: '1.25rem' }}>
                {cp.options.map((opt, idx) => (
                  <label
                    key={idx}
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: 8,
                      padding: '0.625rem 0.75rem',
                      marginBottom: 4,
                      borderRadius: 6,
                      background: checkpointAnswer === String(idx) ? 'var(--surface)' : 'transparent',
                      border: '1px solid',
                      borderColor: checkpointAnswer === String(idx) ? 'var(--accent)' : 'var(--border)',
                      cursor: 'pointer',
                      fontSize: '0.875rem',
                    }}
                  >
                    <input
                      type="radio"
                      name="checkpoint"
                      value={String(idx)}
                      checked={checkpointAnswer === String(idx)}
                      onChange={() => setCheckpointAnswer(String(idx))}
                      style={{ accentColor: 'var(--accent)' }}
                    />
                    {opt}
                  </label>
                ))}
              </div>
            )}

            {/* Written answer */}
            {cp.questionType === 'written' && (
              <div style={{ marginBottom: '1.25rem' }}>
                <textarea
                  className="fl-textarea"
                  value={checkpointAnswer}
                  onChange={(e) => setCheckpointAnswer(e.target.value)}
                  placeholder="Type your answer…"
                  rows={4}
                  style={{ width: '100%' }}
                />
              </div>
            )}

            {/* Result display */}
            {checkpointResult && (
              <div style={{
                padding: '1rem',
                borderRadius: 8,
                marginBottom: '1rem',
                background: checkpointResult.isCorrect ? 'var(--success-bg, #0f2e1a)' : 'var(--danger-bg, #2e0f0f)',
                border: '1px solid',
                borderColor: checkpointResult.isCorrect ? 'var(--success)' : 'var(--danger)',
              }}>
                <div style={{ fontWeight: 600, marginBottom: '0.5rem' }}>
                  {checkpointResult.isCorrect ? '✓ Correct!' : '✗ Incorrect'}
                </div>
                <p style={{ fontSize: '0.875rem', lineHeight: 1.5 }}>{checkpointResult.explanation}</p>
              </div>
            )}

            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
              {!checkpointResult && (
                <button
                  className="fl-btn fl-btn--primary"
                  onClick={handleSubmitCheckpoint}
                  disabled={!checkpointAnswer || answerCheckpointMutation.isPending}
                >
                  {answerCheckpointMutation.isPending ? 'Submitting…' : 'Submit Answer'}
                </button>
              )}
              {checkpointResult && (
                <button className="fl-btn fl-btn--primary" onClick={handleCloseCheckpoint}>
                  {checkpointResult.canContinue ? 'Continue' : 'Try again'}
                </button>
              )}
            </div>
          </div>
        </div>
      </div>
    )
  }

  // Fallback
  return (
    <div className="fl-content">
      <div className="fl-empty">
        <p>Loading lesson…</p>
      </div>
    </div>
  )
}

// Simple markdown renderer
function MarkdownContent({ content }: { content: string }) {
  const lines = content.split('\n')
  const elements: React.ReactNode[] = []
  let inCodeBlock = false
  let codeLines: string[] = []

  const flushCode = () => {
    if (codeLines.length > 0) {
      const code = codeLines.join('\n')
      elements.push(
        <pre key={`code-${elements.length}`} style={{
          background: 'var(--surface)',
          padding: '1rem',
          borderRadius: 6,
          overflowX: 'auto',
          fontSize: '0.8125rem',
          lineHeight: 1.5,
          marginBottom: '1rem',
          border: '1px solid var(--border)',
        }}>
          <code>{code}</code>
        </pre>,
      )
      codeLines = []
    }
  }

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]

    if (line.startsWith('```')) {
      if (inCodeBlock) {
        flushCode()
        inCodeBlock = false
      } else {
        inCodeBlock = true
      }
      continue
    }

    if (inCodeBlock) {
      codeLines.push(line)
      continue
    }

    // Headings
    if (line.startsWith('## ')) {
      elements.push(<h2 key={i} style={{ fontSize: '1.25rem', fontWeight: 600, margin: '1.25rem 0 0.5rem' }}>{line.slice(3)}</h2>)
      continue
    }
    if (line.startsWith('# ')) {
      elements.push(<h1 key={i} style={{ fontSize: '1.5rem', fontWeight: 700, margin: '1.5rem 0 0.75rem' }}>{line.slice(2)}</h1>)
      continue
    }

    // Tables
    if (line.startsWith('|') && line.endsWith('|')) {
      const cells = line.split('|').filter(Boolean).map((c) => c.trim())
      const isHeader = lines[i + 1]?.startsWith('|') && lines[i + 1]?.includes('---')
      if (i === 0 || lines[i - 1] === '' || lines[i - 1]?.startsWith('|')) {
        elements.push(
          <div key={i} style={{ display: 'table-row' }}>
            {cells.map((cell, ci) => (
              <span key={ci} style={{
                display: 'table-cell',
                padding: '4px 12px',
                fontWeight: isHeader ? 600 : 400,
                borderBottom: isHeader ? '2px solid var(--border)' : '1px solid var(--border)',
                fontSize: '0.8125rem',
              }}>
                {renderInline(cell)}
              </span>
            ))}
          </div>,
        )
        if (isHeader) {
          // Skip the separator row
          i++
        }
        continue
      }
    }

    // Horizontal rule
    if (line.startsWith('---')) {
      elements.push(<hr key={i} style={{ border: 'none', borderTop: '1px solid var(--border)', margin: '1rem 0' }} />)
      continue
    }

    // Empty line
    if (line.trim() === '') {
      elements.push(<div key={i} style={{ height: '0.5rem' }} />)
      continue
    }

    // Regular paragraph with inline formatting
    elements.push(
      <p key={i} style={{ marginBottom: '0.5rem', lineHeight: 1.7 }}>{renderInline(line)}</p>,
    )
  }

  // Flush any remaining code block
  if (inCodeBlock) {
    flushCode()
  }

  return <>{elements}</>
}

function renderInline(text: string): React.ReactNode {
  const parts: React.ReactNode[] = []
  let remaining = text
  let idx = 0

  while (remaining.length > 0) {
    // Inline code
    const codeMatch = remaining.match(/`([^`]+)`/)
    if (codeMatch && codeMatch.index !== undefined) {
      if (codeMatch.index > 0) parts.push(remaining.slice(0, codeMatch.index))
      parts.push(
        <code key={`code-${idx}`} style={{
          background: 'var(--surface)',
          padding: '1px 4px',
          borderRadius: 3,
          fontSize: '0.8125rem',
          fontFamily: 'var(--font-mono)',
        }}>
          {codeMatch[1]}
        </code>,
      )
      remaining = remaining.slice(codeMatch.index + codeMatch[0].length)
      idx++
      continue
    }

    // Bold
    const boldMatch = remaining.match(/\*\*([^*]+)\*\*/)
    if (boldMatch && boldMatch.index !== undefined) {
      if (boldMatch.index > 0) parts.push(remaining.slice(0, boldMatch.index))
      parts.push(<strong key={`bold-${idx}`}>{boldMatch[1]}</strong>)
      remaining = remaining.slice(boldMatch.index + boldMatch[0].length)
      idx++
      continue
    }

    parts.push(remaining)
    break
  }

  return <>{parts}</>
}
