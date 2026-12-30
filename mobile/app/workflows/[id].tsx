import { useLocalSearchParams } from 'expo-router';

import { WorkflowScreen } from '@/features/workflows/WorkflowScreen';

/** Route `/workflows/[id]`: one workflow, its steps and its runs. */
export default function WorkflowRoute() {
  const { id } = useLocalSearchParams<{ id: string }>();
  return <WorkflowScreen workflowId={id} />;
}
