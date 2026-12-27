import { Logo } from '@area/ui';
import { Link } from 'react-aria-components';
import { useTranslation } from 'react-i18next';

/** The logo, which leads to the first page. */
export function HomeLink() {
  const { t } = useTranslation();

  return (
    <Link href="/" className="grid min-h-target content-center md:max-[1099px]:min-h-[58px]">
      <Logo label={t('layout.brand.default')} />
    </Link>
  );
}
