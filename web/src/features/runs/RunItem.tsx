import type { Schema } from '@area/api-client';
import type { Ref } from 'react';
import { Button, Disclosure, DisclosurePanel, Heading } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import styles from '@/features/runs/RunItem.module.css';
import { RunSteps } from '@/features/runs/RunSteps';

interface RunItemProps {
  run: Schema<'Run'>;
  services: Schema<'Service'>[];
  buttonRef?: Ref<HTMLButtonElement> | undefined;
}

/** A run: how it ended and when. It opens on its steps, which are loaded only then. */
export function RunItem({ run, services, buttonRef }: RunItemProps) {
  const { t, i18n } = useTranslation();
  const date = run.startedAt ?? run.createdAt;
  const format = new Intl.DateTimeFormat(i18n.language, {
    dateStyle: 'medium',
    timeStyle: 'medium',
  });

  return (
    <Disclosure className={styles.run}>
      {({ isExpanded }) => (
        <>
          <Heading level={2} className={styles.heading}>
            <Button ref={buttonRef} slot="trigger" className={styles.trigger}>
              <span>
                {run.status === 'failed' && <span aria-hidden="true">⚠ </span>}
                {t(`runs.status.${run.status}`)}
                {' · '}
                <time dateTime={date} className={styles.date}>
                  {format.format(new Date(date))}
                </time>
              </span>
              <span aria-hidden="true">{isExpanded ? '▴' : '▾'}</span>
            </Button>
          </Heading>
          <DisclosurePanel>
            {isExpanded && <RunSteps runId={run.id} services={services} />}
          </DisclosurePanel>
        </>
      )}
    </Disclosure>
  );
}
