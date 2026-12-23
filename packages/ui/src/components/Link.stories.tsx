import type { Meta, StoryObj } from '@storybook/react-vite';
import { Link } from './Link';

const meta: Meta = { title: 'Base/Link' };

export default meta;

export const Text: StoryObj = { render: () => <Link href="#services">Services</Link> };

export const NewTab: StoryObj = {
  render: () => (
    <Link href="#docs" external newTabLabel="new tab">
      Documentation
    </Link>
  ),
};
