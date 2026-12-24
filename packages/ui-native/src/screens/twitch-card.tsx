/** The block of Twitch, on the screens `Services` and `Store`: it waits, then gets reconnected. */
import { CircleCheck, Unplug } from 'lucide-react-native';
import { useEffect, useRef, useState } from 'react';
import { Button } from '../components/Button';
import { ServiceCard } from '../components/ServiceCard';
import { useCopy } from './frame';
import { setTwitchConnected, useTwitchConnected } from './services-sample';

/** How long the sample takes to come back from the browser. */
export const browserDelay = 900;

const copy = {
  fr: {
    waiting: 'Twitch a retiré l’accès le 14 décembre. « Live Twitch » attend.',
    broken: 'À reconnecter',
    connected: 'Connecté',
    reconnect: 'Reconnecter Twitch',
    pending: 'Retour du navigateur…',
    done: 'C’est bon : « Live Twitch » repart. Le prochain live sera annoncé dans #lives.',
    refused: 'Twitch n’a pas donné l’accès. Réessaie, puis accepte dans le navigateur.',
  },
  en: {
    waiting: 'Twitch removed the access on 14 December. “Live Twitch” is waiting.',
    broken: 'Reconnect',
    connected: 'Connected',
    reconnect: 'Reconnect Twitch',
    pending: 'Back from the browser…',
    done: 'All good: “Live Twitch” starts again. The next stream will be announced in #lives.',
    refused: 'Twitch did not give the access. Try again, then accept in the browser.',
  },
};

export function TwitchCard({ isRefusedFirst = false }: { isRefusedFirst?: boolean }) {
  const t = useCopy(copy);
  const isConnected = useTwitchConnected();
  const [isPending, setPending] = useState(false);
  const [isFresh, setFresh] = useState(false);
  const [error, setError] = useState<boolean>(false);
  const refusals = useRef(isRefusedFirst ? 1 : 0);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const reconnect = () => {
    setPending(true);
    setError(false);
    timer.current = setTimeout(() => {
      setPending(false);
      if (refusals.current > 0) {
        refusals.current -= 1;
        setError(true);
        return;
      }
      setFresh(true);
      setTwitchConnected(true);
    }, browserDelay);
  };

  return (
    <ServiceCard
      name="Twitch"
      account="lea_live"
      mark="Tw"
      provider="twitch"
      state={isConnected ? 'connected' : 'attention'}
      status={
        isConnected ? { icon: CircleCheck, label: t.connected } : { icon: Unplug, label: t.broken }
      }
      message={isConnected ? t.done : t.waiting}
      isFresh={isFresh}
      {...(error && { error: t.refused })}
      {...(!isConnected && {
        action: (
          <Button
            label={isPending ? t.pending : t.reconnect}
            variant="cassis"
            isFullWidth
            isPending={isPending}
            pendingLabel={t.pending}
            onPress={reconnect}
          />
        ),
      })}
    />
  );
}
