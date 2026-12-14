import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import styles from '@/features/services/ServiceCard.module.css';
import { useLocalizedText } from '@/i18n/useLocalizedText';

interface ServiceCardProps {
  service: Schema<'Service'>;
  /** Left out while the connections of the user are not known. */
  connections?: Schema<'Connection'>[] | undefined;
}

/** A service of the catalogue: its connection, its actions and its reactions. */
export function ServiceCard({ service, connections }: ServiceCardProps) {
  const { t } = useTranslation();
  const localized = useLocalizedText();

  return (
    <article className={styles.card}>
      <h2 className={styles.name}>{localized(service.name)}</h2>
      {service.description && <p className={styles.text}>{localized(service.description)}</p>}
      <ConnectionStatus service={service} connections={connections} />
      <ComponentList title={t('services.actions.default')} components={service.actions} />
      <ComponentList title={t('services.reactions.default')} components={service.reactions} />
    </article>
  );
}

/** Writes the state of the connection as text, never as a colour alone. */
function ConnectionStatus({ service, connections }: ServiceCardProps) {
  const { t } = useTranslation();
  const connection = connections?.find(({ serviceId }) => serviceId === service.id);

  if (service.auth.type === 'none') {
    return <p className={styles.status}>{t('services.status.not_needed')}</p>;
  }
  if (!connections) return null;
  return (
    <p className={styles.status}>
      {t(`services.status.${connection?.status ?? 'not_connected'}`)}
      {connection?.accountLabel &&
        ` · ${t('services.account.default', { account: connection.accountLabel })}`}
    </p>
  );
}

interface ComponentListProps {
  title: string;
  components: Schema<'Component'>[];
}

function ComponentList({ title, components }: ComponentListProps) {
  const localized = useLocalizedText();
  if (components.length === 0) return null;

  return (
    <>
      <h3 className={styles.subtitle}>{title}</h3>
      <ul className={styles.components}>
        {components.map(({ id, description }) => (
          <li key={id}>{localized(description)}</li>
        ))}
      </ul>
    </>
  );
}
