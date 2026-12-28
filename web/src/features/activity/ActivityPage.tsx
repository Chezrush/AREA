import type { Schema } from '@area/api-client';
import { Link, PageHeader, Panel, Select, Text } from '@area/ui';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { RetryAlert } from '@/components/RetryAlert';
import { usePageTitle } from '@/components/usePageTitle';
import { StatsTable } from '@/features/activity/StatsTable';
import { useFormats } from '@/features/activity/useFormats';
import { PERIODS, type Period, useStats } from '@/features/activity/useStats';
import { errorMessage } from '@/i18n/errorMessage';

const STATUSES = ['succeeded', 'failed', 'rejected', 'expired'] as const;

/** How much the workflows of the user ran over a period and which ones fail, at `/activity`. */
export function ActivityPage() {
  const { t } = useTranslation();
  const [period, setPeriod] = useState<Period>(7);
  const stats = useStats(period);
  usePageTitle(t('activity.title.default'));

  return (
    <>
      <PageHeader title={t('activity.title.default')} />
      <Select
        isLabelInline
        label={t('activity.period.label')}
        placeholder={t('activity.period.label')}
        value={String(period)}
        options={PERIODS.map((days) => ({
          id: String(days),
          label: t(`activity.period.days${days}`),
        }))}
        onChange={(id) => setPeriod(PERIODS.find((days) => String(days) === id) ?? period)}
      />
      {/* Always there, so that screen readers hear the new numbers after a change of period. */}
      <div role="status">
        {stats.isPending && <Text tone="muted">{t('activity.loading.default')}</Text>}
        {stats.data && <Summary stats={stats.data} />}
      </div>
      {stats.isError && !stats.data && (
        <RetryAlert isRetrying={stats.isFetching} onRetry={stats.refetch}>
          {errorMessage(t, stats.error.message)}
        </RetryAlert>
      )}
      {stats.data && stats.data.total > 0 && <Details stats={stats.data} />}
    </>
  );
}

function Summary({ stats }: { stats: Schema<'RunStats'> }) {
  const { t } = useTranslation();
  const format = useFormats();
  const { from, to, total, failureRate, longestSeconds } = stats;
  const dates = { from: format.day(from), to: format.day(to) };

  if (total === 0) return <Text>{t('activity.summary.empty', dates)}</Text>;

  return (
    <Text>
      {t('activity.summary.runs', { ...dates, total })}{' '}
      {failureRate === undefined
        ? t('activity.summary.noneFinished')
        : t('activity.summary.failureRate', { rate: format.rate(failureRate) })}
      {longestSeconds !== undefined &&
        ` ${t('activity.summary.longest', { duration: format.duration(longestSeconds) })}`}
    </Text>
  );
}

function Details({ stats }: { stats: Schema<'RunStats'> }) {
  const { t } = useTranslation();
  const format = useFormats();
  const unfinished = stats.total - stats.succeeded - stats.failed - stats.rejected - stats.expired;
  const statuses = STATUSES.map((status) => ({
    key: status,
    name: t(`runs.status.${status}`),
    values: [stats[status]],
  }));

  return (
    <>
      <Text variant="label" tone="muted">
        {t('activity.utc.default')}
      </Text>
      <StatsTable
        title={t('activity.totals.title')}
        columns={[t('activity.column.status'), t('activity.column.runs')]}
        rows={[
          ...statuses,
          { key: 'unfinished', name: t('activity.totals.unfinished'), values: [unfinished] },
        ]}
      />
      {stats.failingWorkflows.length === 0 ? (
        <Panel title={t('activity.failing.title')} isBare>
          <Text>{t('activity.failing.none')}</Text>
        </Panel>
      ) : (
        <StatsTable
          title={t('activity.failing.title')}
          columns={[
            t('activity.column.workflow'),
            t('activity.column.failedRuns'),
            t('activity.column.finishedRuns'),
          ]}
          rows={stats.failingWorkflows.map(({ workflowId, name, failed, finished }) => ({
            key: workflowId,
            textValue: name ?? t('activity.failing.deleted'),
            name:
              name === undefined ? (
                t('activity.failing.deleted')
              ) : (
                <Link href={`/workflows/${workflowId}/runs`}>{name}</Link>
              ),
            values: [failed, finished],
          }))}
        />
      )}
      <StatsTable
        title={t('activity.days.title')}
        columns={[
          t('activity.column.day'),
          t('activity.column.runs'),
          ...STATUSES.map((status) => t(`runs.status.${status}`)),
        ]}
        rows={[...stats.days].reverse().map((day) => ({
          key: day.date,
          textValue: format.day(day.date),
          name: (
            <time dateTime={day.date} className="whitespace-nowrap">
              {format.day(day.date)}
            </time>
          ),
          values: [day.total, ...STATUSES.map((status) => day[status])],
        }))}
      />
    </>
  );
}
