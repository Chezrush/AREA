import type { Schema } from '@area/api-client';
import { FormMessage } from '@area/ui';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useSearchParams } from 'react-router';
import { errorMessage } from '@/i18n/errorMessage';
import { useLocalizedText } from '@/i18n/useLocalizedText';

interface ConnectionResultProps {
  services: Schema<'Service'>[] | undefined;
  connections: Schema<'Connection'>[] | undefined;
}

/** Says how the authorization ended, when a service sends the user back to this page. */
export function ConnectionResult({ services, connections }: ConnectionResultProps) {
  const { t } = useTranslation();
  const localized = useLocalizedText();
  const [params, setParams] = useSearchParams();
  const [result] = useState(() => ({
    serviceId: params.get('connected'),
    error: params.get('error'),
  }));
  const isInAddress = params.has('connected') || params.has('error');

  // The message must not come back when the page is reloaded.
  useEffect(() => {
    if (isInAddress) setParams({}, { replace: true });
  }, [isInAddress, setParams]);

  // Anyone can write ?connected= in a link: only the connections of the server prove it.
  const isConnected = connections?.some(
    ({ serviceId, status }) => serviceId === result.serviceId && status === 'connected',
  );
  const service = isConnected && services?.find(({ id }) => id === result.serviceId);

  return (
    <>
      {result.error && <FormMessage>{errorMessage(t, result.error)}</FormMessage>}
      {/* Always there, so that screen readers hear the message. Empty, it takes no room. */}
      <div role="status" className="empty:absolute">
        {service && (
          <FormMessage kind="success" isAnnounced={false}>
            {t('services.connected.default', { service: localized(service.name) })}
          </FormMessage>
        )}
      </div>
    </>
  );
}
