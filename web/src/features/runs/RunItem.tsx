import type { Schema } from '@area/api-client';
import { Disclosure, runStatus, StatusBadge } from '@area/ui';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { RunSteps } from '@/features/runs/RunSteps';

interface RunItemProps {
  run: Schema<'Run'>;
  services: Schema<'Service'>[];
}

/** A run: how it ended and when. It opens on its steps, which are loaded only then. */
export function RunItem({ run, services }: RunItemProps) {
  const { t, i18n } = useTranslation();
  const [isExpanded, setIsExpanded] = useState(false);
  const date = run.startedAt ?? run.createdAt;
  const format = new Intl.DateTimeFormat(i18n.language, {
    dateStyle: 'medium',
    timeStyle: 'medium',
  });

  return (
    <Disclosure
      level={2}
      onExpandedChange={setIsExpanded}
      title={
        <span className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2">
          <StatusBadge {...runStatus[run.status]} label={t(`runs.status.${run.status}`)} />{' '}
          <time dateTime={date}>{format.format(new Date(date))}</time>
        </span>
      }
    >
      {isExpanded && <RunSteps runId={run.id} services={services} />}
    </Disclosure>
  );
}
