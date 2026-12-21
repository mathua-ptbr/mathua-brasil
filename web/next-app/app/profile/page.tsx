'use client'

import { useEffect, useMemo, useState } from 'react'
import Link from 'next/link'
import { useTheme } from '../../hooks/useTheme'
import { getUserInfo, ensureGuestId, ensureGuestToken, getGuestId, isLoggedIn, isStaffRole, type UserInfo } from '../../lib/auth'
import { ensureDicebearAvatar, resolveAvatar } from '../../lib/dicebear'
import { getActivity, getProgress, getWeaknesses, getDueReviews, getEfficacy, getScores, getSettings, getMe, getTimedQuiz, getConfig, getMyLeague } from '../../lib/api'
import type { DailyActivity, Scores, WeaknessRes, ConceptProgress, EfficacyReport, TimedQuizSummaryRes } from '../../lib/api'
import ProfileHeader from '../../components/ProfileHeader'
import ActivityHeatmap from '../../components/ActivityHeatmap'
import StrugglesSection from '../../components/StrugglesSection'
import ProfileSkeleton from '../../components/skeletons/ProfileSkeleton'
import { AppSidebar, type AppSidebarProps } from '../../components/app-sidebar'
import { ChevronsRight } from '../../components/icons'
import BottomTabs from '../../components/BottomTabs'
import { SidebarInset, SidebarProvider, SidebarTrigger } from '../../components/ui/sidebar'
import RecommendedTaskList from '../../components/RecommendedTaskList'
import DailyGoalControl, { getGuestGoal } from '../../components/DailyGoalControl'
import { frontierConceptTitle, isNewUser, type Shelf } from '../../lib/nextUp'
import { fetchShelf } from '../../lib/recommendations'
import { concepts as conceptCatalog } from '../../lib/conceptData'
import { HourglassIcon, PauseIcon } from '@animateicons/react/lucide'

// UserInfo is imported rather than redeclared. This page had its own copy of the shape, which
// is ADR-043's failure mode in its smallest form: a second schema describing the same payload,
// so a field added to the real one type-checks here as a *missing property* instead of as a
// change and when `role` arrived from /api/auth/me, this copy did not have it. The compiler
// said the field did not exist, which is the one symptom of the duplication that anyone noticed;
// the other is that it never would have been noticed at all.

// Every branch below returns through this. /profile used to repeat
// <SidebarProvider>…</SidebarProvider> in some return paths and nothing at all in others, and
// the chrome was opt-in per branch. That is how this page ended up with no mobile navigation
// and no theme control: three of the six paths, both error paths and the "Loading scores…"
// wait, simply opted out, and the tab bar was never restored when BottomTabs came back. Wrapping
// once makes a bare branch impossible to write by accident, which is the failure itself.
//
// `isStaffRole` used to live here as a second copy of the predicate, and it is now
// imported from lib/auth: the copy here had no way to learn that the server's staff set is
// moderator-or-above, so the two answers to "is this account staff" were free to disagree, 
// which is the duplicate-schema failure in its smallest form (ADR-043).

function ProfileShell({
  children,
  ...sidebarProps
}: { children: React.ReactNode } & AppSidebarProps) {
  return (
    <>
      <SidebarProvider>
        <AppSidebar {...sidebarProps} />
        <SidebarInset>
          {/* The opener for the overlay sheet, dressed as the same control the collapsed desktop
              rail uses: λ over a right-pointing chevron. shadcn's SidebarTrigger defaults to a bare
              λ, which on mobile is the app's logo sitting at the top-left behaving like a wordmark
              rather than a button, the exact thing 114a3e25 fixed on the desktop rail and the
              reason this opener was missed here. On mobile the nav slides in from the left, so
              right is also the honest direction for it to point. */}
          <div className="mb-2 flex justify-start md:hidden px-4 sm:px-6 pt-8">
            <SidebarTrigger variant="ghost" className="flex-col gap-0.5">
              <span aria-hidden="true" className="font-mono text-sm text-mathua-blue">λ</span>
              <ChevronsRight size={10} className="text-mathua-muted" />
            </SidebarTrigger>
          </div>
          {children}
        </SidebarInset>
      </SidebarProvider>
      {/* lg:hidden, so this restores mobile navigation and leaves the desktop rail alone. The
          ghost SidebarTrigger above stays because it is what opens the sheet. */}
      <BottomTabs />
    </>
  )
}

export default function ProfilePage() {
  const { mounted } = useTheme()

  const [user, setUser] = useState<UserInfo | null>(null)
  const [scores, setScores] = useState<Scores | null>(null)
  const [activity, setActivity] = useState<DailyActivity[]>([])
  const [progress, setProgress] = useState<Record<string, ConceptProgress>>({})
  const [weaknesses, setWeaknesses] = useState<WeaknessRes | null>(null)
  const [efficacy, setEfficacy] = useState<EfficacyReport | null>(null)
  const [dueReviews, setDueReviews] = useState(0)
  const [timedQuiz, setTimedQuiz] = useState<TimedQuizSummaryRes | null>(null)
  const [shelf, setShelf] = useState<Shelf | null>(null)
  const [shelfFailed, setShelfFailed] = useState(false)
  // Placement is the server's record, not local storage's. `isLoggedIn` accounts
  // fetch it from /api/auth/me; a stale `mathua_user` must not resurrect the
  // diagnostic as an active task.
  const [placementCompleted, setPlacementCompleted] = useState<boolean | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [goalOverride, setGoalOverride] = useState<number | null>(null)
  const [leagueTier, setLeagueTier] = useState<string | null>(null)
  const [avatarUrl, setAvatarUrl] = useState<string | undefined>(undefined)
  const [avatarPreset, setAvatarPreset] = useState<number | null>(null)
  // /profile builds its own shell instead of using AppShell, so it has to read
  // the friends flag itself. Without this the sidebar entry appeared on every
  // AppShell page and vanished only here.
  const [friendsEnabled, setFriendsEnabled] = useState(false)

  // Guest daily-goal override (server default applies otherwise).
  useEffect(() => {
    if (mounted && !getUserInfo()) {
      setGoalOverride(getGuestGoal())
    }
  }, [mounted])

  // The friends entry follows a server flag. /profile owns its shell, so this
  // is the one page that has to ask for the flag itself; a failed read leaves
  // the entry hidden rather than offering a page that may answer 404.
  useEffect(() => {
    if (!mounted) return
    let live = true
    getConfig()
      .then((cfg) => {
        if (live) setFriendsEnabled(cfg?.friends_enabled === true)
      })
      .catch(() => {
        if (live) setFriendsEnabled(false)
      })
    return () => { live = false }
  }, [mounted])

  const effScores = useMemo(
    () => (scores && goalOverride ? { ...scores, daily_xp_goal: goalOverride } : scores),
    [scores, goalOverride],
  )

  // New = nothing mastered and no answered questions anywhere.
  const isNew = scores != null && isNewUser({ conceptsMastered: scores.concepts_mastered, activity })

  // The head, as the engine ranked it.
  //
  // This used to be re-derived here from `progress`, `weaknesses`, `activity`, `dueReviews`
  // and `scores`, five inputs the browser combined with its own copy of the eligibility and
  // ranking rules, which had already drifted from internal/scheduler: a duplicated XP award
  // that still halved reviews, and a different ranking order. Now it arrives decided.
  //
  // A null shelf is the pre-fetch state rather than an empty one: rendering "nothing
  // recommended" while the request is in flight would misreport the learner.
  const head = shelf

  // What the head names, for "where am I". A due mastery check or review is an action, not
  // a frontier, so skip those and name the first concept the engine actually offers. The
  // engine still owns the name and the destination: a learner is never shown one concept's
  // name and sent to another.
  const frontierLabel = frontierConceptTitle(head)


  useEffect(() => {
    if (!mounted) return

    // Requests started here outlive the page. When a learner navigates away or a
    // test file's last case finishes, a `.then` that lands after teardown calls
    // setState on a document that no longer exists, and React resolves that through
    // `window` and throws `ReferenceError: window is not defined`. Vitest counts an
    // unhandled error as a failure even when every test passes, so the guard is what
    // keeps a correct suite from going red, and it also closes the same warning for
    // a learner who leaves mid-load.
    let alive = true

    const info = getUserInfo()
    setUser(info)
    // Ensure guest has an ephemeral id so profile/diagnostic works without account
    if (!info) {
      ensureGuestId()
      // Best-effort: mint a guest bearer token so the guest reads their own
      // progress/scores as themselves (no credential = 401 for UUID rows).
      ensureGuestToken()
    }

      // Avatar precedence lives in resolveAvatar (shared with Header):
      // custom upload > Google photo > DiceBear pick > legacy preset >
      // automatic initial.
      const hydrateAvatar = (s: {
        avatar_custom?: boolean
        avatar_dicebear?: { style: string; seed: string } | null
        avatar_preset?: number | null
      }) => {
        const resolved = resolveAvatar(info, s)
        setAvatarPreset(resolved.preset ?? null)
        setAvatarUrl(resolved.url)
      }
      getSettings().then(s => {
        if (alive) hydrateAvatar(s)
      }).catch(() => {
        if (alive && info?.avatar_url) setAvatarUrl(info.avatar_url)
      })
      // Surprise DiceBear combo for photo-less users (all auth flows land here).
      ensureDicebearAvatar().then(pick => {
        if (alive && pick) hydrateAvatar({ avatar_dicebear: { style: pick.style, seed: pick.seed } })
      }).catch(() => {})

     async function fetchData() {
      try {
        if (info) {
          const [scoresRes, activityRes, progressRes, weaknessesRes] = await Promise.all([
            getScores(info!.student_id).catch(() => null as Scores | null),
            getActivity().catch(() => [] as DailyActivity[]),
            getProgress(info!.student_id).catch(() => ({} as Record<string, ConceptProgress>)),
            getWeaknesses().catch(() => ({ by_domain: {} } as WeaknessRes)),
          ])
          if (!alive) return
          if (!scoresRes) {
            // 401 or fetch failure, token likely expired (JWT_SECRET rotated) or network.
            // Keep guest-like state so page doesn't hang on "Loading scores…"
            setError('Sessão expirada ou pontuações indisponíveis, entre novamente')
          }
          setScores(scoresRes as Scores | null)
          setActivity(activityRes)
          setProgress(progressRes)
          setWeaknesses(weaknessesRes)
          getDueReviews().then(r => {
            if (alive) setDueReviews(r.count)
          }).catch(() => {})
          getTimedQuiz().then(t => {
            if (alive) setTimedQuiz(t)
          }).catch(() => {})
          getEfficacy().then(e => {
            if (alive) setEfficacy(e)
          }).catch(() => {})
          // Placement from the server. The client must not infer diagnostic
          // completion from the displayed question or from local storage.
          getMe().then(me => {
            if (alive) setPlacementCompleted(me.diagnostic_completed ?? false)
          }).catch(() => {
            if (alive) setPlacementCompleted(info?.diagnostic_completed ?? false)
          })
          // The frame follows the current league. Lifetime XP is the
          // qualification: a learner who has earned nothing keeps the plain
          // avatar, and a demotion changes the tier on the next read.
          getMyLeague().then(league => {
            if (!alive || !league) return
            setLeagueTier(league.tier || null)
          }).catch(() => {})
          // The recommendation is the engine's answer, not a re-ranking of the fetches above.
          // Fetched beside them rather than derived from them: the report's numbers and the
          // recommendation come from one authority each, and neither is computed from the other.
          fetchShelf()
            .then((next) => {
              if (!alive) return
              setShelf(next)
              setShelfFailed(false)
            })
            .catch(() => {
              if (!alive) return
              setShelf(null)
              setShelfFailed(true)
            })
        } else {
          // Guest: fetch progress via ephemeral guest_id so Study answers are visible
          const guestId = getGuestId() || ''
          const [activityRes, progressRes] = await Promise.all([
            getActivity().catch(() => [] as DailyActivity[]),
            guestId ? getProgress(guestId).catch(() => ({} as Record<string, ConceptProgress>)) : Promise.resolve({} as Record<string, ConceptProgress>),
          ])
          if (!alive) return
          setActivity(activityRes as DailyActivity[])
          setScores(null)
          setProgress(progressRes as Record<string, ConceptProgress>)
          setWeaknesses(null)
        }
      } catch {
        if (alive && info) setError('Não foi possível carregar os dados do perfil')
      } finally {
        if (alive) setLoading(false)
      }
    }

    fetchData()

    return () => {
      alive = false
    }
  }, [mounted])

  const monoFont = "var(--font-jetbrains-mono), 'JetBrains Mono', monospace"

  if (!mounted) {
    return <div style={{ background: 'var(--bg)', minHeight: '100vh' }} />
  }

  if (loading) {
    return (
      <ProfileShell name="…" studentId="…" showFriends={friendsEnabled}>
        <ProfileSkeleton />
      </ProfileShell>
    )
  }

  if (error) {
    return (
      <ProfileShell name="…" studentId="…" showFriends={friendsEnabled}>
        <div className="mx-auto px-4 sm:px-6 py-20 overflow-x-hidden min-w-0">
          <div
            style={{
              fontFamily: monoFont,
              fontSize: 13,
              color: 'var(--text-muted)',
              textAlign: 'center',
            }}
          >
            {error}
          </div>
        </div>
      </ProfileShell>
    )
  }

  if (!user) {
    return (
      <ProfileShell name="Convidado" studentId={getGuestId() || 'guest'} showFriends={friendsEnabled}>
          <div id="profile-main" className="mx-auto w-full max-w-[820px] min-w-0 px-4 sm:px-6 py-8 sm:py-12 overflow-x-hidden">
          <div className="border border-mathua-border p-6 text-center bg-mathua-surface min-w-0">
            <h2 className="font-serif text-[1.2rem] text-mathua-primary mb-2">Bem-vindo ao seu perfil</h2>
            <p className="font-mono text-xs text-mathua-secondary mb-4">Entre para acompanhar XP, ofensiva e domínio. Seu mapa de atividades aparecerá aqui assim que você começar a praticar.</p>
            <div className="flex flex-col sm:flex-row flex-wrap gap-3 justify-center">
              <Link href="/login" className="w-full sm:w-auto border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center text-center whitespace-nowrap">Entrar</Link>
              <Link href="/onboard" className="w-full sm:w-auto border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center text-center whitespace-nowrap">Iniciar teste diagnóstico →</Link>
              <Link href="/learn" className="w-full sm:w-auto border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center text-center whitespace-nowrap">Testar como convidado →</Link>
            </div>
          </div>

          <section id="activity" aria-label="Atividade" className="mt-6 min-w-0 scroll-mt-28">
            <h2 className="mb-3 font-mono text-[11px] uppercase tracking-wider text-mathua-muted">
              Atividade
            </h2>
            <div className="w-full max-w-full min-w-0 overflow-hidden">
              <ActivityHeatmap data={activity} />
            </div>
          </section>

          </div>
      </ProfileShell>
    )
  }

  if (user && !scores) {
    // Avoid infinite "Loading scores…" when token is expired or backend returns 401.
    // Show actionable error with sign-in CTA instead of hanging.
    if (error) {
      return (
        <ProfileShell name={user.name} studentId={user.student_id} isAdmin={isStaffRole(user.role)} showFriends={friendsEnabled}>
          <div className="mx-auto px-4 sm:px-6 py-20 overflow-x-hidden min-w-0">
            <div style={{ fontFamily: monoFont, fontSize: 13, color: 'var(--text-muted)', textAlign: 'center' }}>
              {error}
              <div className="mt-4 flex gap-3 justify-center">
                <Link href="/login" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center">Entrar</Link>
                <button type="button" onClick={() => window.location.reload()} className="border border-mathua-border text-mathua-secondary px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center">Tentar novamente</button>
              </div>
            </div>
          </div>
        </ProfileShell>
      )
    }
    return (
      <ProfileShell name={user.name} studentId={user.student_id} isAdmin={isStaffRole(user.role)} showFriends={friendsEnabled}>
        <div className="mx-auto px-4 sm:px-6 py-20 overflow-x-hidden min-w-0">
          <div style={{ fontFamily: monoFont, fontSize: 13, color: 'var(--text-muted)', textAlign: 'center' }}>
            Carregando pontuações…
          </div>
        </div>
      </ProfileShell>
    )
  }

  return (
    <ProfileShell
      name={user.name}
      studentId={user.student_id}
      username={user.username}
      level={scores?.level}
      streak={scores?.current_streak}
      avatarUrl={avatarUrl}
      avatarPreset={avatarPreset}
      dueReviews={dueReviews}
      isAdmin={isStaffRole(user.role)}
      showFriends={friendsEnabled}
    >
        <a href="#profile-main" className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:bg-mathua-surface focus:px-4 focus:py-2 focus:font-mono focus:text-xs focus:text-mathua-blue">
          Pular para o conteúdo do perfil
        </a>
        <div id="profile-main" className="mx-auto w-full max-w-[820px] min-w-0 px-4 sm:px-6 py-8 sm:py-12 overflow-x-hidden">
          <div className="min-w-0">
        {/* One header: identity, XP, where you are, and the small actions folded onto it so they
            do not each become their own block. */}
        <ProfileHeader
          name={user.name}
          scores={effScores ?? scores}
          avatarSeed={user.student_id}
          avatarUrl={avatarPreset !== null ? undefined : avatarUrl}
          avatarPreset={avatarPreset}
          leagueTier={leagueTier}
          leagueWeeklyXp={(effScores ?? scores).xp_total}
          catalogue={conceptCatalog}
          progress={progress}
          frontierLabel={frontierLabel}
          footer={
            <>
              {(isNew && placementCompleted === false) && (
                <Link href="/onboard" className="text-mathua-blue hover:text-mathua-blue-hover">
                  Novo por aqui? Faça o diagnóstico →
                </Link>
              )}
              <Link href="/plan" className="text-mathua-blue hover:text-mathua-blue-hover">
                Planejar seu aprendizado →
              </Link>
              {/* /how-it-works was reachable only from the landing-page header and a line on the
                  docs index, so once a learner was inside the app there was no path to the page
                  that explains the numbers on this one. It belongs here, next to Plan. */}
              <Link href="/how-it-works" className="text-mathua-blue hover:text-mathua-blue-hover">
                Como o Mathua funciona →
              </Link>
              {effScores && !isLoggedIn() && (
                <DailyGoalControl
                  current={effScores.daily_xp_goal}
                  onSaved={g => {
                    setGoalOverride(g)
                    const sid = user.student_id || getGuestId() || ''
                    if (sid) {
                      getScores(sid).then(setScores).catch(() => {})
                    }
                  }}
                />
              )}
            </>
          }
        />

        {/* Activity is the second thing on the page. */}
        <section id="activity" aria-label="Atividade" className="mt-6 min-w-0 scroll-mt-28">
          <h2 className="mb-3 font-mono text-[11px] uppercase tracking-wider text-mathua-muted">
            Atividade
          </h2>
          <div className="w-full max-w-full min-w-0 overflow-hidden">
            <ActivityHeatmap data={activity} />
          </div>
        </section>

        {scores.paused_until && (
          <div className="mt-6 w-full max-w-full min-w-0 overflow-hidden border border-mathua-border bg-mathua-surface p-4 flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3">
            <p className="flex items-center gap-2 font-mono text-xs text-mathua-primary min-w-0">
              <PauseIcon
                size={14}
                duration={1.5}
                color="var(--text-primary, currentColor)"
                aria-hidden="true"
              />
              <span className="min-w-0 break-words [overflow-wrap:anywhere] leading-snug">
                Pausado até {scores.paused_until}: revisões pendentes estão ocultas
              </span>
            </p>
            <Link href="/settings" className="w-full sm:w-auto sm:shrink-0 border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-4 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center text-center whitespace-nowrap">
              Retomar
            </Link>
          </div>
        )}

        {dueReviews > 0 && (
          <Link
            href="/review"
            className="mt-6 flex w-full min-w-0 flex-col gap-2 bg-mathua-surface border border-mathua-blue-faint px-4 py-3 hover:border-mathua-blue transition-colors sm:flex-row sm:items-center sm:justify-between"
          >
            <span className="flex items-center gap-2 font-mono text-xs text-mathua-blue min-w-0">
              {/* An icon, not the hourglass emoji (U+23F3) this replaced. Decorative: the
                  sentence beside it already says what the line is, so a screen reader
                  announcing "hourglass" would only add noise. */}
              <HourglassIcon
                size={14}
                duration={1.5}
                color="var(--accent-blue)"
                aria-hidden="true"
              />
              <span className="min-w-0 break-words [overflow-wrap:anywhere] leading-snug">
                {dueReviews} conceito{dueReviews !== 1 ? 's' : ''} para revisar
              </span>
            </span>
            <span className="font-mono text-[11px] text-mathua-blue border border-mathua-blue-faint px-3 py-1.5 shrink-0 inline-flex items-center justify-center min-h-[36px] w-full sm:w-auto text-center whitespace-nowrap">
              Revisar agora →
            </span>
          </Link>
        )}

        {/* Whether the check is open is the server's fact, carried by quiz_due.
            quiz_active says the server already holds a live run, so the same
            destination resumes it instead of starting another. The raw gate value
            stays on the server. */}
        {scores && scores.quiz_due && (
          <div className="mt-6 w-full min-w-0 overflow-hidden border border-mathua-blue bg-mathua-surface p-4 flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3">
            <div className="w-full sm:flex-1 min-w-0">
              <div className="flex flex-col items-start gap-1.5 sm:flex-row sm:items-center sm:gap-2 flex-wrap">
                <span className="shrink-0 bg-mathua-blue text-white px-2 py-0.5 font-mono text-[10px] uppercase tracking-wider">
                  {scores.quiz_active ? 'Avaliação em andamento' : 'Avaliação pendente'}
                </span>
                <span className="break-words font-mono text-[11px] sm:text-xs text-mathua-primary">
                  {scores.quiz_active ? 'Verificação de domínio em andamento' : 'Verificação de domínio recomendada'}
                </span>
              </div>
            </div>
            <Link href="/goals?quiz=1" className="w-full sm:w-auto sm:shrink-0 border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center text-center whitespace-nowrap">
              {scores.quiz_active ? 'Retomar verificação de domínio →' : 'Iniciar verificação de domínio →'}
            </Link>
          </div>
        )}

        {timedQuiz && (timedQuiz.due || timedQuiz.active || timedQuiz.latest) && (
          <div className="mt-6 w-full min-w-0 overflow-hidden border border-mathua-border p-4 flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3">
            <div className="w-full sm:flex-1 min-w-0">
              <div className="flex flex-col items-start gap-1.5 sm:flex-row sm:items-center sm:gap-2 flex-wrap">
                <span className="shrink-0 border border-mathua-blue text-mathua-blue px-2 py-0.5 font-mono text-[10px] uppercase tracking-wider">
                  {timedQuiz.active ? 'Quiz cronometrado em andamento' : timedQuiz.due ? 'Quiz cronometrado pendente' : 'Quiz cronometrado'}
                </span>
                <span className="break-words font-mono text-[11px] sm:text-xs text-mathua-primary">
                  {timedQuiz.active
                    ? 'Retome sua tentativa cronometrada'
                    : timedQuiz.due
                      ? `${timedQuiz.eligible_xp.toLocaleString('pt-BR')}/${timedQuiz.gate_xp.toLocaleString('pt-BR')} XP elegível obtido`
                      : `Último resultado: ${timedQuiz.latest?.correct_count}/${timedQuiz.latest?.question_count}`}
                </span>
              </div>
            </div>
            <Link href="/timed-quiz" className="w-full sm:w-auto sm:shrink-0 border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center text-center whitespace-nowrap">
              {timedQuiz.active ? 'Retomar quiz cronometrado →' : timedQuiz.due ? 'Iniciar quiz cronometrado →' : 'Ver resultado →'}
            </Link>
          </div>
        )}

        <RecommendedTaskList
          shelf={head}
          loading={shelf === null && !shelfFailed}
          failed={shelfFailed}
          excludeHref={scores?.quiz_due ? '/goals?quiz=1' : undefined}
        />

        {efficacy && efficacy.concepts_touched > 0 && (
          <section id="how-doing" aria-label="Como você está indo" className="mt-6 min-w-0 scroll-mt-28">
            <h2 className="mb-2 font-mono text-[11px] uppercase tracking-wider text-mathua-muted">
              Como você está indo
            </h2>
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 min-w-0">
              {[
                { label: '1ª tentativa', value: `${Math.round(efficacy.first_pass_rate * 100)}%`, hint: 'acerto na 1ª tentativa' },
                { label: 'Até 2ª tentativa', value: `${Math.round(efficacy.second_pass_rate * 100)}%`, hint: 'acerto em até 2 tentativas' },
                { label: 'Média de tentativas', value: efficacy.avg_attempts_per_concept.toFixed(2).replace('.', ','), hint: 'por conceito' },
                { label: 'Conceitos', value: efficacy.concepts_touched.toLocaleString('pt-BR'), hint: `${efficacy.total_attempts.toLocaleString('pt-BR')} tentativa${efficacy.total_attempts === 1 ? '' : 's'}` },
              ].map(m => (
                <div key={m.label} className="border border-mathua-border bg-mathua-surface p-3 min-w-0">
                  <div className="font-mono text-[10px] uppercase text-mathua-muted">{m.label}</div>
                  <div className="font-mono text-xl text-mathua-blue mt-1 truncate">{m.value}</div>
                  <div className="font-mono text-[10px] text-mathua-secondary mt-0.5 truncate">{m.hint}</div>
                </div>
              ))}
            </div>
          </section>
        )}

        <section id="struggles" aria-label="Dificuldades" className="mt-6 min-w-0 scroll-mt-28">
          <StrugglesSection weaknesses={weaknesses} />
          <div className="mt-2">
            <Link href="/history" className="font-mono text-[11px] text-mathua-blue hover:text-mathua-blue-hover">
              Todas as questões que você respondeu →
            </Link>
          </div>
        </section>
          </div>
        </div>
    </ProfileShell>
  )
}
