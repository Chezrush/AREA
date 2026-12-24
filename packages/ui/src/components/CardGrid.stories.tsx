import type { Meta, StoryObj } from '@storybook/react-vite';
import { Card } from './Card';
import { CardGrid } from './CardGrid';

const meta: Meta = { title: 'Structure/CardGrid' };

export default meta;

export const Grid: StoryObj = {
  render: () => (
    <CardGrid size="sm">
      <Card>One</Card>
      <Card variant="outline">Two</Card>
      <Card variant="alert">Three</Card>
    </CardGrid>
  ),
};
