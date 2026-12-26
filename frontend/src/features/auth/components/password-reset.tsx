'use client';

import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { useLocale, useTranslations } from 'next-intl';
import { useForm } from 'react-hook-form';
import { Link, useRouter } from '@/i18n/navigation';
import { forgotPassword, resetPassword } from '../api/auth-api';
import { useAuthOptions } from '../hooks/use-auth-options';
import { forgotFormSchema, resetFormSchema, type ForgotFormValues, type ResetFormValues } from '../schemas';
import { useAuthStore } from '../store/auth-store';
import { Notice } from '@/shared/components/ui';
import { Field, FormError, PasswordField, SubmitButton } from './fields';

const linkClass = 'inline-block text-sm text-text underline-offset-4 hover:underline';

export function ForgotPasswordForm() {
  const t = useTranslations('auth');
  const locale = useLocale();
  const off = useAuthOptions().data?.passwordReset === false;
  const send = useMutation({ mutationFn: (v: ForgotFormValues) => forgotPassword({ ...v, locale }) });
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ForgotFormValues>({ resolver: zodResolver(forgotFormSchema), defaultValues: { email: '' } });

  return (
    <form noValidate className="space-y-5" onSubmit={handleSubmit((v) => send.mutate(v))}>
      <FormError error={send.error} />
      {off ? (
        <Notice kind="warning">{t('errors.email_not_configured')}</Notice>
      ) : send.isSuccess ? (
        // Never says whether the address has an account.
        <Notice kind="success">{t('forgot.sent')}</Notice>
      ) : (
        <>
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
          <SubmitButton pending={send.isPending}>{t('forgot.submit')}</SubmitButton>
        </>
      )}
      <Link href="/login" className={linkClass}>
        {t('forgot.back')}
      </Link>
    </form>
  );
}

export function ResetPasswordForm() {
  const t = useTranslations('auth');
  const router = useRouter();
  const clear = useAuthStore((s) => s.clear);
  const reset = useMutation({
    // The token is in the URL fragment, which browsers never send to a server.
    mutationFn: ({ password }: ResetFormValues) =>
      resetPassword({ token: new URLSearchParams(window.location.hash.slice(1)).get('token') || '-', password }),
    onSuccess: () => {
      clear(); // every session of the account was revoked
      router.replace('/login?reset=1');
    },
  });
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ResetFormValues>({ resolver: zodResolver(resetFormSchema), defaultValues: { password: '' } });

  return (
    <form noValidate className="space-y-5" onSubmit={handleSubmit((v) => reset.mutate(v))}>
      <FormError error={reset.error} />
      <PasswordField
        label={t('account.newPassword')}
        autoComplete="new-password"
        autoFocus
        hint={t('account.passwordHint')}
        error={errors.password?.message}
        {...register('password')}
      />
      <SubmitButton pending={reset.isPending}>{t('reset.submit')}</SubmitButton>
      <Link href="/forgot-password" className={linkClass}>
        {t('reset.again')}
      </Link>
    </form>
  );
}
