import type { InfiniteData, UseInfiniteQueryResult } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { errorMessage } from '@/i18n/errorMessage';

interface ShowMoreProps {
  list: UseInfiniteQueryResult<InfiniteData<{ items: { id: string }[] }>>;
  /** Gets the id of the first item added: focus goes there, as the button may go away. */
  onAdded: (id: string) => void;
}

/** Button that adds the next page to a list, while there is one. */
export function ShowMore({ list, onAdded }: ShowMoreProps) {
  const { t } = useTranslation();

  async function showMore() {
    const { data, isError } = await list.fetchNextPage();
    const first = data?.pages.at(-1)?.items[0];
    if (first && !isError) onAdded(first.id);
  }

  return (
    <>
      {list.isFetchNextPageError && <Alert>{errorMessage(t, list.error.message)}</Alert>}
      {list.hasNextPage && (
        <p>
          <Button
            variant="secondary"
            isPending={list.isFetchingNextPage}
            pendingLabel={t('list.more.pending')}
            onPress={showMore}
          >
            {t('list.more.default')}
          </Button>
        </p>
      )}
    </>
  );
}
