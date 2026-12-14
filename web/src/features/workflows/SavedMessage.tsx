import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useLocation, useNavigate } from 'react-router';
import styles from '@/features/workflows/SavedMessage.module.css';

/** Says that the workflow was saved, when the builder sends the user to this page. */
export function SavedMessage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { pathname, state } = useLocation();
  const [saved] = useState<unknown>(state?.saved);

  // The message must not come back when the page is reloaded.
  useEffect(() => {
    if (state?.saved) navigate(pathname, { replace: true, state: null });
  }, [state, navigate, pathname]);

  if (typeof saved !== 'string') return null;
  return (
    <p role="status" className={styles.saved}>
      {t('workflows.saved.default', { name: saved })}
    </p>
  );
}
