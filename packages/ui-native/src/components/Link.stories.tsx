import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Link } from './Link';

const documentationText = 'Documentation';
const termsOfUseText = 'Terms of use';

const meta = {
  title: 'Actions/Link',
  component: Link,
  args: { href: 'https://example.org', children: 'Terms of use' },
} satisfies Meta<typeof Link>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ gap: 12, padding: 16 }}>
      <Link href="https://example.org">{termsOfUseText}</Link>
      <Link href="https://example.org" external newTabLabel="opens in the browser">
        {documentationText}
      </Link>
    </View>
  ),
};
