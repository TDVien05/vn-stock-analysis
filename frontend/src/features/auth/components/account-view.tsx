'use client';

import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useForm } from 'react-hook-form';
import { Link } from '@/i18n/navigation';
import { Panel, Skeleton, Notice } from '@/shared/components/ui';
import { changePassword, updateProfile } from '../api/auth-api';
import { useAuthOptions } from '../hooks/use-auth-options';
import { useSession } from '../hooks/use-session';
import { passwordFormSchema, profileFormSchema, type PasswordFormValues, type ProfileFormValues } from '../schemas';
import { useAuthStore } from '../store/auth-store';
import type { User } from '../types';
import { Field, FormError, PasswordField, SubmitButton } from './fields';

function ProfileForm({ user }: { user: User }) {
  const t = useTranslations('auth.account');
  const setUser = useAuthStore((s) => s.setUser);
  const save = useMutation({ mutationFn: updateProfile, onSuccess: setUser });
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ProfileFormValues>({
    resolver: zodResolver(profileFormSchema),
    defaultValues: { fullName: user.fullName },
  });
  return (
    <form noValidate className="mt-4 space-y-5" onSubmit={handleSubmit((v) => save.mutate(v))}>
      <FormError error={save.error} />
      {save.isSuccess && <Notice kind="success">{t('profileSaved')}</Notice>}
      <Field label={t('email')} value={user.email} readOnly autoComplete="email" hint={t('emailHint')} />
      <Field
        label={t('fullName')}
        autoComplete="name"
        error={errors.fullName?.message}
        {...register('fullName')}
      />
      <SubmitButton pending={save.isPending} className="">
        {t('saveProfile')}
      </SubmitButton>
    </form>
  );
}

function PasswordForm() {
  const t = useTranslations('auth.account');
  const setSession = useAuthStore((s) => s.setSession);
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<PasswordFormValues>({
    resolver: zodResolver(passwordFormSchema),
    defaultValues: { currentPassword: '', newPassword: '' },
  });
  const save = useMutation({
    mutationFn: changePassword,
    onSuccess: (res) => {
      setSession(res);
      reset();
    },
  });
  return (
    <form noValidate className="mt-4 space-y-5" onSubmit={handleSubmit((v) => save.mutate(v))}>
      <FormError error={save.error} />
      {save.isSuccess && <Notice kind="success">{t('passwordSaved')}</Notice>}
      <PasswordField
        label={t('currentPassword')}
        autoComplete="current-password"
        error={errors.currentPassword?.message}
        {...register('currentPassword')}
      />
      <PasswordField
        label={t('newPassword')}
        autoComplete="new-password"
        hint={t('passwordHint')}
        error={errors.newPassword?.message}
        {...register('newPassword')}
      />
      <SubmitButton pending={save.isPending} className="">
        {t('savePassword')}
      </SubmitButton>
    </form>
  );
}

/** Accounts made through Google have no password: a first one is set through "Forgot password". */
function NoPassword() {
  const t = useTranslations('auth.account');
  const tf = useTranslations('auth.forgot');
  const canReset = useAuthOptions().data?.passwordReset === true;
  return (
    <p className="mt-4 text-sm text-text-muted">
      {t('noPassword')}{' '}
      {canReset ? (
        <>
          {t('noPasswordSet')}{' '}
          <Link href="/forgot-password" className="text-text underline underline-offset-4">
            {tf('link')}
          </Link>
        </>
      ) : (
        t('noPasswordOnly')
      )}
    </p>
  );
}

export function AccountView() {
  const t = useTranslations('auth.account');
  const { user } = useSession();
  return (
    <div className="space-y-4">
      <header className="border-b border-hairline pb-4">
        <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
        <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
      </header>
      {user ? (
        <div className="grid items-start gap-4 lg:grid-cols-2">
          <Panel title={t('profile')}>
            <ProfileForm key={user.id} user={user} />
          </Panel>
          <Panel title={t('password')}>
            {user.hasPassword ? <PasswordForm key={user.id} /> : <NoPassword />}
          </Panel>
        </div>
      ) : (
        <Skeleton className="h-64 w-full" />
      )}
    </div>
  );
}
