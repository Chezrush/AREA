import type { Provider } from '@area/ui-tokens/logos';
import { Text, View } from 'react-native';
import { type Tone, text, useTheme } from '../theme';
import { Card } from './Card';
import { ServiceDrop } from './ServiceDrop';

/** Props of {@link ServerSummary}. */
export interface ServerSummaryProps {
  /** What answered, such as "AREA 1.4 answers, with 7 services". */
  title: string;
  services: readonly { mark: string; name: string; color: Tone; provider?: Provider }[];
}

/** What was found at a server address. */
export function ServerSummary({ title, services }: ServerSummaryProps) {
  const { colors } = useTheme();
  return (
    <Card>
      <Text style={[text.bodyStrong, { color: colors.ink }]}>{title}</Text>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', paddingLeft: 6 }}>
        {services.map((service) => (
          <View key={service.name} style={{ marginLeft: -6 }}>
            <ServiceDrop
              mark={service.mark}
              color={service.color}
              size="sm"
              {...(service.provider && { provider: service.provider })}
            />
          </View>
        ))}
      </View>
      <Text style={[text.label, { color: colors.ink2 }]}>
        {services.map((service) => service.name).join(', ')}
      </Text>
    </Card>
  );
}
