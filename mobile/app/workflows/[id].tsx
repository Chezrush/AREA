import { useLocalSearchParams } from 'expo-router';

import { RunHistoryScreen } from '@/features/workflows/RunHistoryScreen';

/** Route `/workflows/[id]`: the run history of one workflow. */
export default function WorkflowHistoryRoute() {
  const { id } = useLocalSearchParams<{ id: string }>();
  return <RunHistoryScreen workflowId={id} />;
}
