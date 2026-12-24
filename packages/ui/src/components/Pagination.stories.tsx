import type { Meta, StoryObj } from '@storybook/react-vite';
import { Kbd } from './Kbd';
import { Pagination } from './Pagination';

const meta: Meta = { title: 'Data/Pagination' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <Pagination
      summary="1–10 of 18 240"
      hints={
        <>
          <Kbd>J</Kbd>
          <Kbd>K</Kbd> browse
        </>
      }
      previousLabel="Previous page"
      nextLabel="Next page"
      onNext={() => {}}
    />
  ),
};
