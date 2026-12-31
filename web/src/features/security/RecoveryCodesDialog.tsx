import { Button, Code, Dialog, FormMessage, Text } from '@area/ui';
import { Check, Copy, KeyRound } from 'lucide-react';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useBlocker } from 'react-router';

interface RecoveryCodesDialogProps {
  codes: string[];
  onClose: () => void;
}

/**
 * Shows the recovery codes the one time the server gives them. Only its button closes it: not
 * Escape, not a click outside, and not the back button of a phone.
 */
export function RecoveryCodesDialog({ codes, onClose }: RecoveryCodesDialogProps) {
  const { t } = useTranslation();
  const [copy, setCopy] = useState<'copied' | 'failed'>();
  const blocker = useBlocker(true);

  useEffect(() => {
    if (blocker.state === 'blocked') blocker.reset();
  }, [blocker]);

  // The browser asks before a reload or a closed tab loses them.
  useEffect(() => {
    const warn = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener('beforeunload', warn);
    return () => window.removeEventListener('beforeunload', warn);
  }, []);

  const copyAll = async () => {
    try {
      await navigator.clipboard.writeText(codes.join('\n'));
      setCopy('copied');
    } catch {
      setCopy('failed');
    }
  };

  return (
    <Dialog
      isOpen
      isDanger
      onOpenChange={() => {}}
      title={t('security.codes.title')}
      icon={KeyRound}
      color="mandarine"
      actions={
        <>
          <Button
            variant="soft"
            icon={copy === 'copied' ? Check : Copy}
            label={t(copy === 'copied' ? 'security.codes.copied' : 'security.codes.copy')}
            onPress={copyAll}
          />
          <Button label={t('security.codes.done')} onPress={onClose} />
        </>
      }
    >
      <Text>{t('security.codes.intro')}</Text>
      <ul
        aria-label={t('security.codes.list')}
        className="grid grid-cols-[repeat(auto-fill,minmax(12rem,1fr))] gap-2 rounded-card bg-s2 p-4 select-all"
      >
        {codes.map((code) => (
          <li key={code}>
            <Code>{code}</Code>
          </li>
        ))}
      </ul>
      <p role="status" className="sr-only">
        {copy === 'copied' && t('security.codes.copied')}
      </p>
      {copy === 'failed' && <FormMessage>{t('security.codes.copyFailed')}</FormMessage>}
    </Dialog>
  );
}
