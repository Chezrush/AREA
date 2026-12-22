import { getLang } from './lib/i18n';
export default async function RootLayout({ children }: { children: React.ReactNode }) {
  return <html lang={await getLang()}><body><main>{children}</main></body></html>;
}
