import { Button, FormMessage } from '@area/ui';
import type { InfiniteData, UseInfiniteQueryResult } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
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
      {list.isFetchNextPageError && (
        <FormMessage>{errorMessage(t, list.error.message)}</FormMessage>
      )}
      {list.hasNextPage && (
        <div className="flex justify-center">
          <Button
            variant="soft"
            size="sm"
            label={t('list.more.default')}
            isPending={list.isFetchingNextPage}
            pendingLabel={t('list.more.pending')}
            onPress={showMore}
          />
        </div>
      )}
    </>
  );
}
