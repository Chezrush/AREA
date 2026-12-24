import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Heading } from '../components/Heading';
import { Text } from '../components/Text';
import { phones } from './frame';

const notes = {
  home: {
    title: 'Mes AREA',
    same: [
      'Les titres-affiches, les blocs au sirop qui coulent l’un sur l’autre, les interrupteurs.',
      'Chaque état garde son icône et son mot : « En cours », « Actif », « En pause ».',
    ],
    ios: [
      'Dock flottant en verre, posé au-dessus du contenu.',
      'Barre d’état avec l’îlot, indicateur d’accueil en bas.',
    ],
    android: [
      'Barre de navigation Material pleine largeur, opaque, avec l’indicateur sous l’onglet actif.',
      'Contenu bord à bord sous la barre d’état, barre de gestes en bas.',
    ],
  },
  areadetail: {
    title: 'Détail d’un AREA',
    same: [
      'L’en-tête au sirop, la chaîne qui avance, l’interrupteur.',
      'La chaîne complète, en lecture seule, et les dernières exécutions.',
    ],
    ios: ['Bouton retour rond, en haut à gauche.'],
    android: ['Flèche de retour dans la barre d’application.'],
  },
  profile: {
    title: 'Profil et réglages',
    same: [
      'Langue, thème, notifications, adresse du serveur, déconnexion.',
      'Le compte se gère sur le web : photo, identités liées, export, suppression.',
    ],
    ios: [
      'Valeur à droite et chevron.',
      'Le thème se choisit dans un menu flottant.',
      '« Se déconnecter » ouvre une feuille d’actions.',
    ],
    android: [
      'Valeur sous le titre, pas de chevron.',
      'Le thème se choisit dans un dialogue à boutons radio.',
      '« Se déconnecter » ouvre un dialogue Material.',
    ],
  },
} as const;

const headings = { same: 'Ce qui ne change pas', ios: 'Sur iOS', android: 'Sur Android' } as const;

/** Each phone is its own page: the look of a platform is chosen when a page loads. */
function Phone({ story, platform }: { story: string; platform: keyof typeof phones }) {
  const { width, height } = phones[platform];
  return (
    <View style={{ gap: 8 }}>
      <Text variant="strong">{`${platform === 'ios' ? 'iOS' : 'Android'} · ${width} × ${height}`}</Text>
      <iframe
        title={`${story} ${platform}`}
        src={`iframe.html?id=mobile-screens-${story}--${platform}&viewMode=story&scheme=light`}
        width={width + 32}
        height={height + 32}
        style={{ border: 0 }}
      />
    </View>
  );
}

function SideBySide({ screen }: { screen: keyof typeof notes }) {
  const note = notes[screen];
  return (
    <View style={{ gap: 16 }}>
      <Heading level={1}>{note.title}</Heading>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 16 }}>
        <Phone story={screen} platform="ios" />
        <Phone story={screen} platform="android" />
        <View style={{ width: 280, gap: 8 }}>
          {(['same', 'ios', 'android'] as const).map((part) => (
            <View key={part} style={{ gap: 6 }}>
              <Heading level={2} size="title">
                {headings[part]}
              </Heading>
              {note[part].map((line) => (
                <Text key={line} variant="label">
                  {line}
                </Text>
              ))}
            </View>
          ))}
        </View>
      </View>
    </View>
  );
}

const meta = {
  title: 'Mobile/Screens/SideBySide',
  component: SideBySide,
  parameters: { layout: 'padded' },
} satisfies Meta<typeof SideBySide>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Home: Story = { args: { screen: 'home' } };
export const AreaDetail: Story = { args: { screen: 'areadetail' } };
export const Profile: Story = { args: { screen: 'profile' } };
