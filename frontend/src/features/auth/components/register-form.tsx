'use client';

import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useSearchParams } from 'next/navigation';
import { useForm } from 'react-hook-form';
import { Link, useRouter } from '@/i18n/navigation';
import { safeRedirectPath } from '@/shared/utils/safe-redirect';
import { registerAccount } from '../api/auth-api';
import { useAuthOptions } from '../hooks/use-auth-options';
import { registerFormSchema, type RegisterFormValues } from '../schemas';
import { useAuthStore } from '../store/auth-store';
import { Field, FormError, FormNotice, PasswordField, SubmitButton } from './fields';
import { GoogleSignIn } from './google-button';

export function RegisterForm() {
  const t = useTranslations('auth');
  const router = useRouter();
  const next = useSearchParams().get('next');
  const setSession = useAuthStore((s) => s.setSession);
  const closed = useAuthOptions().data?.registration === false;
  const signUp = useMutation({ mutationFn: registerAccount, onSuccess: setSession });
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterFormValues>({
    resolver: zodResolver(registerFormSchema),
    defaultValues: { fullName: '', email: '', password: '' },
  });

  const login = (
    <p className="text-sm text-text-muted">
      {t('register.haveAccount')}{' '}
      <Link
        href={next ? `/login?next=${encodeURIComponent(next)}` : '/login'}
        className="text-text underline-offset-4 hover:underline"
      >
        {t('login.submit')}
      </Link>
    </p>
  );
  if (closed) {
    return (
      <div className="space-y-5">
        <FormNotice>{t('errors.registration_disabled')}</FormNotice>
        {login}
      </div>
    );
  }

  return (
    <form
      noValidate
      className="space-y-5"
      onSubmit={handleSubmit((values) =>
        signUp.mutate(values, { onSuccess: () => router.replace(safeRedirectPath(next, '/dashboard')) }),
      )}
    >
      <FormError error={signUp.error} />
      <GoogleSignIn />
      <Field
        label={t('account.fullName')}
        autoComplete="name"
        autoFocus
        error={errors.fullName?.message}
        {...register('fullName')}
      />
      <Field
        label={t('login.email')}
        type="email"
        autoComplete="email"
        inputMode="email"
        placeholder={t('login.emailPlaceholder')}
        error={errors.email?.message}
        {...register('email')}
      />
      <PasswordField
        label={t('login.password')}
        autoComplete="new-password"
        hint={t('account.passwordHint')}
        error={errors.password?.message}
        {...register('password')}
      />
      <SubmitButton pending={signUp.isPending}>{t('register.submit')}</SubmitButton>
      {login}
    </form>
  );
}
