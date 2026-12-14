import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import styles from '@/features/services/ServiceCard.module.css';
import { ServiceConnection } from '@/features/services/ServiceConnection';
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
      {service.auth.type === 'none' && <p>{t('services.status.not_needed')}</p>}
      {service.auth.type === 'oauth2' && connections && (
        <ServiceConnection
          serviceId={service.id}
          serviceName={localized(service.name)}
          connection={connections.find(({ serviceId }) => serviceId === service.id)}
        />
      )}
      <ComponentList title={t('services.actions.default')} components={service.actions} />
      <ComponentList title={t('services.reactions.default')} components={service.reactions} />
    </article>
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
