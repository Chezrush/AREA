import type { Meta, StoryObj } from '@storybook/react-vite';
import { Checkbox } from './Checkbox';
import { CheckboxGroup } from './CheckboxGroup';

const meta: Meta = { title: 'Forms/CheckboxGroup' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <CheckboxGroup label="Roles that see it" columns={2} defaultValue={['admin', 'ops']}>
      <Checkbox label="Administrator" value="admin" />
      <Checkbox label="Ops" value="ops" />
      <Checkbox label="Support" value="support" />
      <Checkbox label="Product" value="product" />
    </CheckboxGroup>
  ),
};
