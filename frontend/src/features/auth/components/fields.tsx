'use client';

import { Eye, EyeOff, LoaderCircle } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useId, useState, type ReactNode } from 'react';
import { Button, FieldError, Input, Label, type InputProps } from '@/shared/components/ui';
import { ApiError } from '@/shared/lib/http-client';

const KNOWN_ERRORS = [
  'invalid_credentials',
  'rate_limited',
  'validation_error',
  'network',
  'email_taken',
  'wrong_password',
  'registration_disabled',
  'invalid_reset_token',
  'email_not_configured',
] as const;

function errorKey(err: unknown): (typeof KNOWN_ERRORS)[number] | 'unknown' {
  return (err instanceof ApiError && KNOWN_ERRORS.find((k) => k === err.code)) || 'unknown';
}

/** The backend's answer above the fields of an account form. */
export function FormError({ error }: { error: unknown }) {
  const t = useTranslations('auth.errors');
  if (!error) return null;
  return (
    <div role="alert" className="rounded-lg border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger">
      {t(errorKey(error))}
    </div>
  );
}

export function FormNotice({ children }: { children: string }) {
  return (
    <p role="status" className="rounded-lg border border-hairline bg-surface-2 px-3 py-2 text-sm text-text">
      {children}
    </p>
  );
}

interface FieldProps extends InputProps {
  label: string;
  /** Key under `auth.validation`. */
  error?: string;
  hint?: string;
  children?: ReactNode;
}

/** Label, input and message. Spread a react-hook-form `register()` into it. */
export function Field({ label, error, hint, children, ...input }: FieldProps) {
  const t = useTranslations('auth.validation');
  const id = useId();
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{label}</Label>
      <div className="relative">
        <Input id={id} invalid={!!error} aria-describedby={error || hint ? `${id}-note` : undefined} {...input} />
        {children}
      </div>
      {error ? (
        <FieldError id={`${id}-note`} message={t(error)} />
      ) : (
        hint && (
          <p id={`${id}-note`} className="text-xs text-text-muted">
            {hint}
          </p>
        )
      )}
    </div>
  );
}

export function PasswordField(props: FieldProps) {
  const t = useTranslations('auth.login');
  const [show, setShow] = useState(false);
  const Icon = show ? EyeOff : Eye;
  return (
    <Field {...props} type={show ? 'text' : 'password'} className="pr-10">
      <button
        type="button"
        onClick={() => setShow((v) => !v)}
        aria-label={show ? t('hidePassword') : t('showPassword')}
        className="absolute inset-y-0 right-0 flex w-10 items-center justify-center rounded-r-lg text-text-muted hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
      >
        <Icon aria-hidden className="size-4" />
      </button>
    </Field>
  );
}

export function SubmitButton({
  pending,
  children,
  className = 'w-full',
}: {
  pending: boolean;
  children: string;
  className?: string;
}) {
  return (
    <Button type="submit" disabled={pending} className={className}>
      {pending && <LoaderCircle aria-hidden className="size-4 animate-spin motion-reduce:animate-none" />}
      {children}
    </Button>
  );
}
