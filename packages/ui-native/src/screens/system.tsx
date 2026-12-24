/**
 * Stand-ins for what the operating system draws, not the application: the permission prompt of iOS
 * and the in-app browser that holds the page of a provider. For the screen stories only.
 */
import { EllipsisVertical, ExternalLink, Lock, RotateCw, X } from 'lucide-react-native';
import { useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { Icon } from '../components/Icon';
import { InkContext } from '../components/ink';
import { Menu } from '../components/Menu';
import { ToolButton } from '../components/ToolButton';
import { type PhonePlatform, useCopy } from './frame';

const copy = {
  fr: {
    ask: (host: string) => `« AREA » souhaite utiliser « ${host} » pour se connecter`,
    share: 'Cela permet à l’app et au site web de partager des informations vous concernant.',
    cancel: 'Annuler',
    continue: 'Continuer',
    close: 'Fermer',
    more: 'Plus d’options',
    reload: 'Actualiser',
    open: 'Ouvrir dans le navigateur',
    page: (name: string) => `Page de ${name}`,
    wants: (name: string, account: string) =>
      `${name} demande si AREA peut accéder à ton compte ${account}. Ce contenu appartient à ${name}.`,
    allow: 'Autoriser',
  },
  en: {
    ask: (host: string) => `“AREA” wants to use “${host}” to sign in`,
    share: 'This allows the app and website to share information about you.',
    cancel: 'Cancel',
    continue: 'Continue',
    close: 'Close',
    more: 'More options',
    reload: 'Reload',
    open: 'Open in the browser',
    page: (name: string) => `${name} page`,
    wants: (name: string, account: string) =>
      `${name} asks whether AREA may access your account ${account}. This content belongs to ${name}.`,
    allow: 'Authorise',
  },
};

const cover = { position: 'absolute', top: 0, right: 0, bottom: 0, left: 0 } as const;
const grey = '#F2F2F7';
const shade = '#D1D1D6';
const ink = '#1C1C1E';
const blue = '#0062CC';

function Answer({
  label,
  isStrong,
  onPress,
}: {
  label: string;
  isStrong?: boolean;
  onPress: () => void;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      onPress={onPress}
      style={{
        flex: 1,
        minHeight: 48,
        borderRadius: 24,
        alignItems: 'center',
        justifyContent: 'center',
        backgroundColor: 'rgba(120, 120, 128, 0.18)',
      }}
    >
      <Text style={{ color: blue, fontSize: 16, fontWeight: isStrong ? '700' : '400' }}>
        {label}
      </Text>
    </Pressable>
  );
}

/** The question iOS asks before an application opens its sign-in browser. */
export function SystemPrompt({
  host,
  onCancel,
  onContinue,
}: {
  host: string;
  onCancel: () => void;
  onContinue: () => void;
}) {
  const words = useCopy(copy);
  return (
    <View
      style={[
        cover,
        {
          zIndex: 40,
          alignItems: 'center',
          justifyContent: 'center',
          backgroundColor: 'rgba(0, 0, 0, 0.3)',
        },
      ]}
    >
      <View
        role="alertdialog"
        accessibilityViewIsModal
        accessibilityLabel={words.ask(host)}
        style={{ width: 300, gap: 10, padding: 18, borderRadius: 34, backgroundColor: grey }}
      >
        <Text style={{ color: ink, fontSize: 17, fontWeight: '600', textAlign: 'center' }}>
          {words.ask(host)}
        </Text>
        <Text style={{ color: ink, fontSize: 13, textAlign: 'center' }}>{words.share}</Text>
        <View style={{ flexDirection: 'row', gap: 10, marginTop: 8 }}>
          <Answer label={words.cancel} onPress={onCancel} />
          <Answer label={words.continue} isStrong onPress={onContinue} />
        </View>
      </View>
    </View>
  );
}

/** The browser of the system over the application, on the page of a provider. */
export function SystemBrowser({
  platform,
  provider,
  host,
  account,
  onClose,
  onAllow,
}: {
  platform: PhonePlatform;
  provider: string;
  host: string;
  account: string;
  onClose: () => void;
  onAllow: () => void;
}) {
  const [asked, setAsked] = useState<string>();
  const words = useCopy(copy);
  const isIos = platform === 'ios';
  const address = (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 5 }}>
      <Icon icon={Lock} size="sm" color={ink} />
      <Text style={{ color: ink, fontSize: isIos ? 15 : 12, fontWeight: isIos ? '600' : '400' }}>
        {host}
      </Text>
    </View>
  );
  return (
    <View style={[cover, { zIndex: 40, backgroundColor: 'rgba(0, 0, 0, 0.4)' }]}>
      <View
        role="dialog"
        accessibilityViewIsModal
        accessibilityLabel={`${words.page(provider)}, ${host}`}
        style={{
          flex: 1,
          marginTop: isIos ? 58 : 0,
          borderTopLeftRadius: isIos ? 38 : 0,
          borderTopRightRadius: isIos ? 38 : 0,
          overflow: 'hidden',
          backgroundColor: grey,
        }}
      >
        {isIos ? (
          <View
            style={{
              flexDirection: 'row',
              alignItems: 'center',
              justifyContent: 'space-between',
              paddingHorizontal: 16,
              paddingVertical: 8,
            }}
          >
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={words.cancel}
              onPress={onClose}
              style={{ minWidth: 72, minHeight: 48, justifyContent: 'center' }}
            >
              <Text style={{ color: blue, fontSize: 17 }}>{words.cancel}</Text>
            </Pressable>
            {address}
            <View style={{ width: 72 }} />
          </View>
        ) : (
          <View
            style={{
              flexDirection: 'row',
              alignItems: 'center',
              gap: 12,
              paddingHorizontal: 6,
              paddingTop: 44,
              paddingBottom: 8,
              backgroundColor: '#FFFFFF',
            }}
          >
            <InkContext.Provider value={ink}>
              <ToolButton icon={X} aria-label={words.close} onPress={onClose} />
              <View style={{ flex: 1 }}>
                <Text style={{ color: ink, fontSize: 16, fontWeight: '500' }}>{provider}</Text>
                {address}
                {asked !== undefined && (
                  <Text accessibilityLiveRegion="polite" style={{ color: ink, fontSize: 12 }}>
                    {asked}
                  </Text>
                )}
              </View>
              <Menu
                trigger={<ToolButton icon={EllipsisVertical} aria-label={words.more} />}
                items={[
                  { id: 'reload', label: words.reload, icon: RotateCw },
                  { id: 'open', label: words.open, icon: ExternalLink },
                ]}
                // The sample page has nowhere to go: the address bar says what was asked.
                onAction={(id) => setAsked(id === 'reload' ? words.reload : words.open)}
              />
            </InkContext.Provider>
          </View>
        )}
        <View style={{ flex: 1, gap: 14, padding: 24, paddingTop: 34, paddingBottom: 40 }}>
          <View
            style={{
              width: 64,
              height: 64,
              borderRadius: 16,
              alignSelf: 'center',
              backgroundColor: shade,
            }}
          />
          <Text
            accessibilityRole="header"
            style={{ color: ink, fontSize: 17, fontWeight: '600', textAlign: 'center' }}
          >
            {words.page(provider)}
          </Text>
          <Text style={{ color: '#3C3C43', fontSize: 15, textAlign: 'center' }}>
            {words.wants(provider, account)}
          </Text>
          {(['82%', '64%', '74%'] as const).map((width) => (
            <View
              key={width}
              style={{ width, height: 14, borderRadius: 7, backgroundColor: shade }}
            />
          ))}
          <View style={{ flex: 1 }} />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={words.allow}
            onPress={onAllow}
            style={{
              minHeight: 52,
              borderRadius: 12,
              alignItems: 'center',
              justifyContent: 'center',
              backgroundColor: shade,
            }}
          >
            <Text style={{ color: ink, fontSize: 16, fontWeight: '600' }}>{words.allow}</Text>
          </Pressable>
        </View>
      </View>
    </View>
  );
}
