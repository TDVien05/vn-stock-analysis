'use client';

import { zodResolver } from '@hookform/resolvers/zod';
import { useTranslations } from 'next-intl';
import { useSearchParams } from 'next/navigation';
import { useForm } from 'react-hook-form';
import { Link, useRouter } from '@/i18n/navigation';
import { safeRedirectPath } from '@/shared/utils/safe-redirect';
import { useAuthOptions } from '../hooks/use-auth-options';
import { useLogin } from '../hooks/use-login';
import { loginFormSchema, type LoginFormValues } from '../schemas';
import { Field, FormError, FormNotice, PasswordField, SubmitButton } from './fields';

export function LoginForm() {
  const t = useTranslations('auth');
  const router = useRouter();
  const searchParams = useSearchParams();
  const next = searchParams.get('next');
  const loginMutation = useLogin();
  const options = useAuthOptions().data;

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
      onSuccess: () => router.replace(safeRedirectPath(next, '/dashboard')),
    });
  });

  const pending = loginMutation.isPending;

  return (
    <form onSubmit={onSubmit} noValidate className="space-y-5">
      {searchParams.has('reset') && !loginMutation.isError && <FormNotice>{t('reset.done')}</FormNotice>}
      <FormError error={loginMutation.error} />
      <Field
        label={t('login.email')}
        type="email"
        autoComplete="email"
        inputMode="email"
        autoFocus
        placeholder={t('login.emailPlaceholder')}
        error={errors.email?.message}
        {...register('email')}
      />
      <PasswordField
        label={t('login.password')}
        autoComplete="current-password"
        error={errors.password?.message}
        {...register('password')}
      />
      <SubmitButton pending={pending}>{pending ? t('login.submitting') : t('login.submit')}</SubmitButton>
      {options && (
        <div className="flex flex-wrap justify-between gap-x-4 gap-y-2 text-sm">
          {options.registration && (
            <Link
              href={next ? `/register?next=${encodeURIComponent(next)}` : '/register'}
              className="text-text underline-offset-4 hover:underline"
            >
              {t('register.link')}
            </Link>
          )}
          <Link href="/forgot-password" className="text-text-muted underline-offset-4 hover:text-text hover:underline">
            {t('forgot.link')}
          </Link>
        </div>
      )}
    </form>
  );
}
