'use client';

import { useTranslations } from 'next-intl';
import type { Locale } from '@/i18n/routing';
import { Segmented } from '@/shared/components/ui';
import { useLocaleSwitch } from '@/shared/hooks/use-locale-switch';

export function LocaleSwitcher() {
  const t = useTranslations('common');
  const { locale, locales, switchTo, pending } = useLocaleSwitch();

  return (
    <Segmented
      label={t('language')}
      value={locale}
      disabled={pending}
      onChange={(next) => switchTo(next as Locale)}
      options={locales.map((l) => ({
        value: l,
        label: l.toUpperCase(),
        ariaLabel: t(`languages.${l}`),
        title: t(`languages.${l}`),
      }))}
    />
  );
}
