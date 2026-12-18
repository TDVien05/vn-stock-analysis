'use client';

import { zodResolver } from '@hookform/resolvers/zod';
import { Eye, EyeOff, LoaderCircle } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useSearchParams } from 'next/navigation';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { useRouter } from '@/i18n/navigation';
import { Button, FieldError, Input, Label } from '@/shared/components/ui';
import { ApiError } from '@/shared/lib/http-client';
import { safeRedirectPath } from '@/shared/utils/safe-redirect';
import { useLogin } from '../hooks/use-login';
import { loginFormSchema, type LoginFormValues } from '../schemas';

const KNOWN_ERRORS = ['invalid_credentials', 'rate_limited', 'validation_error', 'network'] as const;
type KnownError = (typeof KNOWN_ERRORS)[number];

function errorKey(err: unknown): KnownError | 'unknown' {
  if (err instanceof ApiError && (KNOWN_ERRORS as readonly string[]).includes(err.code)) {
    return err.code as KnownError;
  }
  return 'unknown';
}

export function LoginForm() {
  const t = useTranslations('auth');
  const router = useRouter();
  const searchParams = useSearchParams();
  const [showPassword, setShowPassword] = useState(false);
  const loginMutation = useLogin();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginFormSchema),
    defaultValues: { email: '', password: '' },
  });

  const onSubmit = handleSubmit((values) => {
    loginMutation.mutate(values, {
      onSuccess: () => router.replace(safeRedirectPath(searchParams.get('next'), '/dashboard')),
    });
  });

  const pending = loginMutation.isPending;

  return (
    <form onSubmit={onSubmit} noValidate className="space-y-5">
      {loginMutation.isError && (
        <div
          role="alert"
          className="rounded-lg border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger"
        >
          {t(`errors.${errorKey(loginMutation.error)}`)}
        </div>
      )}

      <div className="space-y-1.5">
        <Label htmlFor="email">{t('login.email')}</Label>
        <Input
          id="email"
          type="email"
          autoComplete="email"
          inputMode="email"
          autoFocus
          placeholder={t('login.emailPlaceholder')}
          invalid={!!errors.email}
          aria-describedby={errors.email ? 'email-error' : undefined}
          {...register('email')}
        />
        <FieldError id="email-error" message={errors.email && t(`validation.${errors.email.message}`)} />
      </div>

      <div className="space-y-1.5">
        <Label htmlFor="password">{t('login.password')}</Label>
        <div className="relative">
          <Input
            id="password"
            type={showPassword ? 'text' : 'password'}
            autoComplete="current-password"
            className="pr-10"
            invalid={!!errors.password}
            aria-describedby={errors.password ? 'password-error' : undefined}
            {...register('password')}
          />
          <button
            type="button"
            onClick={() => setShowPassword((v) => !v)}
            aria-label={showPassword ? t('login.hidePassword') : t('login.showPassword')}
            aria-pressed={showPassword}
            className="absolute inset-y-0 right-0 flex w-10 items-center justify-center rounded-r-lg text-text-muted hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
          >
            {showPassword ? (
              <EyeOff aria-hidden className="size-4" />
            ) : (
              <Eye aria-hidden className="size-4" />
            )}
          </button>
        </div>
        <FieldError
          id="password-error"
          message={errors.password && t(`validation.${errors.password.message}`)}
        />
      </div>

      <Button type="submit" disabled={pending} className="w-full">
        {pending && <LoaderCircle aria-hidden className="size-4 animate-spin motion-reduce:animate-none" />}
        {pending ? t('login.submitting') : t('login.submit')}
      </Button>
    </form>
  );
}
