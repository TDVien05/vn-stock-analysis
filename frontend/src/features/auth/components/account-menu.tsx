'use client';

import { Check, ChevronDown, FileUp, LogIn, LogOut, Settings, UserRound } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useRouter } from '@/i18n/navigation';
import { MenuItem, MenuLabel, MenuSeparator, PopoverMenu } from '@/shared/components/ui';
import { useLocaleSwitch } from '@/shared/hooks/use-locale-switch';
import { cn } from '@/shared/utils/cn';
import { useLogout } from '../hooks/use-logout';
import { useSession } from '../hooks/use-session';

function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return '?';
  const first = parts[0][0] ?? '';
  const last = parts.length > 1 ? (parts[parts.length - 1][0] ?? '') : '';
  return (first + last).toUpperCase();
}

function Avatar({ text, className }: { text?: string; className?: string }) {
  return (
    <span
      aria-hidden
      className={cn(
        'grid size-8 shrink-0 place-items-center rounded-full bg-fill text-xs font-semibold text-text',
        className,
      )}
    >
      {text ?? <UserRound className="size-4 text-text-muted" />}
    </span>
  );
}

/**
 * One compact account row (avatar + name) that opens a menu with language and sign in / sign out,
 * like ChatGPT's sidebar footer. `compact` shows only the avatar (mobile top bar).
 */
export function AccountMenu({ compact = false }: { compact?: boolean }) {
  const t = useTranslations('auth.session');
  const tCommon = useTranslations('common');
  const { user, status } = useSession();
  const logout = useLogout();
  const router = useRouter();
  const { locale, locales, switchTo, pending } = useLocaleSwitch();

  if (status === 'unknown') {
    return <span aria-hidden className={cn('block h-11', compact && 'size-8')} />;
  }

  const name = user ? user.fullName || user.email : t('guest');

  return (
    <PopoverMenu
      label={t('menu')}
      side={compact ? 'bottom' : 'top'}
      menuClassName={compact ? 'right-0 w-60' : 'inset-x-0'}
      trigger={({ open }) =>
        compact ? (
          <Avatar text={user ? initials(name) : undefined} />
        ) : (
          <span
            className={cn(
              'flex h-11 items-center gap-2.5 rounded-lg px-2 transition-colors duration-150 hover:bg-fill',
              open && 'bg-fill',
            )}
          >
            <Avatar text={user ? initials(name) : undefined} />
            <span className="min-w-0 flex-1">
              <span className="block truncate text-sm font-medium text-text">{name}</span>
              {user && <span className="block truncate text-xs text-text-muted">{user.email}</span>}
            </span>
            <ChevronDown
              aria-hidden
              className={cn(
                'size-4 shrink-0 text-text-muted transition-transform duration-150 ease-apple',
                open && 'rotate-180',
              )}
            />
          </span>
        )
      }
    >
      {(close) => (
        <>
          {user && compact && <MenuLabel>{user.email}</MenuLabel>}
          <MenuLabel>{tCommon('language')}</MenuLabel>
          {locales.map((l) => (
            <MenuItem
              key={l}
              checked={l === locale}
              disabled={pending}
              icon={
                <Check aria-hidden className={cn('size-4', l === locale ? 'opacity-100' : 'opacity-0')} />
              }
              onSelect={() => {
                close();
                switchTo(l);
              }}
            >
              {tCommon(`languages.${l}`)}
            </MenuItem>
          ))}
          <MenuSeparator />
          {user && (
            <MenuItem
              icon={<Settings aria-hidden className="size-4" />}
              onSelect={() => {
                close();
                router.push('/account');
              }}
            >
              {t('account')}
            </MenuItem>
          )}
          {user?.role === 'admin' && (
            <MenuItem
              icon={<FileUp aria-hidden className="size-4" />}
              onSelect={() => {
                close();
                router.push('/admin/company');
              }}
            >
              {t('adminCompany')}
            </MenuItem>
          )}
          {user ? (
            <MenuItem
              icon={<LogOut aria-hidden className="size-4" />}
              disabled={logout.isPending}
              onSelect={() => {
                close();
                logout.mutate();
              }}
            >
              {t('logout')}
            </MenuItem>
          ) : (
            <MenuItem
              icon={<LogIn aria-hidden className="size-4" />}
              onSelect={() => {
                close();
                router.push('/login');
              }}
            >
              {t('login')}
            </MenuItem>
          )}
        </>
      )}
    </PopoverMenu>
  );
}
