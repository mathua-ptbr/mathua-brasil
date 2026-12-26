'use client'

import Link from 'next/link'
import type { MyLeague } from '@/lib/api'
import { avatarURL, nameOf, shortDay } from '@/lib/leaderboard-display'
import { shiftWeekKey, weekLabel, weekStartKey } from '@/lib/leaderboard-period'
import LeagueAvatar from '@/components/LeagueAvatar'
import { LeaderboardTableSkeleton } from '@/components/skeletons/LeaderboardSkeleton'
import { Table, TableBody, TableCaption, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { PeriodArrows, WeekPicker } from './period-picker'

const TIER_LABELS: Record<string, string> = {
  bronze: 'Bronze',
  silver: 'Prata',
  gold: 'Ouro',
  platinum: 'Platina',
  diamond: 'Diamante',
}

function tierLabel(tier?: string): string {
  if (!tier) return ''
  return TIER_LABELS[tier.toLowerCase()] ?? tier
}

function outcomeText(league: MyLeague): string {
  switch (league.movement) {
    case 'up':
      return league.to_tier ? `Promovido para ${tierLabel(league.to_tier)}` : 'Promovido'
    case 'down':
      return league.to_tier ? `Rebaixado para ${tierLabel(league.to_tier)}` : 'Rebaixado'
    case 'stay':
      return league.to_tier ? `Permaneceu em ${tierLabel(league.to_tier)}` : 'Permaneceu'
    case 'new':
      return 'Novo nesta liga'
    default:
      return ''
  }
}

export default function LeagueBoard({
  league,
  week,
  earliest,
  loading,
  onWeek,
}: {
  league: MyLeague | null
  week: string
  earliest?: string
  loading: boolean
  onWeek: (week: string) => void
}) {
  const current = weekStartKey(new Date())
  const canGoBack = !earliest || week > earliest
  const canGoForward = week < current
  const outcome = league && league.final ? outcomeText(league) : ''

  if (!loading && league === null) {
    return (
      <p className="px-2 py-8 text-center text-sm text-mathua-muted">
        <Link href="/login" className="text-mathua-blue hover:underline">
          Entre
        </Link>{' '}
        para participar de uma liga.
      </p>
    )
  }

  if (!loading && league && league.tier === '') {
    return (
      <>
        <div className="mb-4 flex flex-wrap items-center justify-center gap-2">
          <PeriodArrows
            onPrev={() => onWeek(shiftWeekKey(week, -1))}
            onNext={() => onWeek(shiftWeekKey(week, 1))}
            prevDisabled={!canGoBack}
            nextDisabled={!canGoForward}
            label="semana"
          />
          <WeekPicker value={week} onChange={onWeek} min={earliest} max={current} />
        </div>
        <p className="px-2 py-8 text-center text-sm text-mathua-muted">
          {league.final
            ? 'Você não estava em uma liga naquela semana.'
            : 'Você ainda não está em uma liga. Responda a uma questão nesta semana para entrar em uma liga Bronze com vaga.'}
        </p>
      </>
    )
  }

  return (
    <div className="min-w-0">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <PeriodArrows
            onPrev={() => onWeek(shiftWeekKey(week, -1))}
            onNext={() => onWeek(shiftWeekKey(week, 1))}
            prevDisabled={!canGoBack}
            nextDisabled={!canGoForward}
            label="semana"
          />
          <WeekPicker value={week} onChange={onWeek} min={earliest} max={current} />
        </div>
        {league && (
          <p className="font-mono text-[11px] text-mathua-muted">
            {shortDay(league.week_start)} a {shortDay(league.week_end)} · {league.size} {league.size === 1 ? 'estudante' : 'estudantes'}
          </p>
        )}
      </div>

      {league && (
        <>
          <div className="mb-4 flex flex-wrap items-baseline justify-between gap-2">
            <h2 className="font-mono text-xs uppercase tracking-wider text-mathua-primary">
              Liga {tierLabel(league.tier)} {league.league_no}
            </h2>
            <div className="flex items-center gap-2">
              {league.final ? (
                <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Encerrado</span>
              ) : (
                <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-blue">Ao vivo</span>
              )}
              {outcome && <span className="font-mono text-[11px] text-mathua-secondary">{outcome}</span>}
            </div>
          </div>
          <p className="mb-4 text-sm text-mathua-secondary">
            {league.final
              ? 'Esta semana foi encerrada. A tabela mostra o resultado final ao término do período.'
              : `Os ${league.promote} primeiros sobem de divisão na próxima segunda-feira e os ${league.demote} últimos descem. Empates em XP são ordenados por nome para manter as posições estáveis.`}
          </p>
        </>
      )}

      <Table className="min-w-[320px] border border-mathua-border bg-mathua-surface">
        <TableCaption className="sr-only">
          Classificação da liga — {weekLabel(week)}
        </TableCaption>
        <TableHeader>
          <TableRow className="hover:bg-transparent">
            <TableHead className="w-10 bg-mathua-surface-elevated p-2.5 text-left sm:w-12 sm:p-[14px_20px]">#</TableHead>
            <TableHead className="bg-mathua-surface-elevated p-2.5 sm:p-[14px_20px]">Estudante</TableHead>
            <TableHead className="bg-mathua-surface-elevated p-2.5 text-right sm:p-[14px_20px]">XP</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {loading && <LeaderboardTableSkeleton rows={8} />}
          {!loading &&
            league?.members.map((member) => (
              <TableRow key={member.id} className={member.is_me ? 'bg-mathua-blue-faint hover:bg-mathua-blue-faint' : undefined}>
                <TableCell className="p-2.5 text-sm text-mathua-muted sm:p-[14px_20px]">{member.rank}</TableCell>
                <TableCell className="max-w-[160px] p-2.5 text-sm font-medium text-mathua-primary sm:max-w-none sm:p-[14px_20px]">
                  <span className="flex min-w-0 items-center gap-2">
                    <LeagueAvatar
                      tier={league.tier}
                      weeklyXp={member.xp}
                      seed={member.id}
                      name={nameOf(member)}
                      size={26}
                      url={avatarURL(member)}
                      className="shrink-0"
                    />
                    <span className="block truncate" title={nameOf(member)}>
                      {nameOf(member)}
                    </span>
                    {member.is_me && (
                      <span className="shrink-0 font-mono text-[10px] uppercase text-mathua-blue">você</span>
                    )}
                  </span>
                </TableCell>
                <TableCell className="whitespace-nowrap p-2.5 text-right text-sm text-mathua-green sm:p-[14px_20px]">
                  {member.xp.toLocaleString('pt-BR')}
                </TableCell>
              </TableRow>
            ))}
        </TableBody>
      </Table>
    </div>
  )
}
