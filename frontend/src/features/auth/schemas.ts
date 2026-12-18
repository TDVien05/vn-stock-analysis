import { z } from 'zod';

// Messages are i18n keys under `auth.validation`, translated in the form.

const email = z.string().trim().min(1, 'emailRequired').pipe(z.email('emailInvalid'));

/** Same rules as the backend: 8 characters or more, at most 72 bytes (the bcrypt limit). */
const newPassword = z
  .string()
  .min(1, 'passwordRequired')
  .refine((p) => p.trim() !== '' && [...p].length >= 8, 'passwordShort')
  .refine((p) => new TextEncoder().encode(p).length <= 72, 'passwordLong');

const fullName = z.string().trim().min(1, 'nameRequired').max(80, 'nameLong');

export const loginFormSchema = z.object({ email, password: z.string().min(1, 'passwordRequired') });
export type LoginFormValues = z.infer<typeof loginFormSchema>;

export const registerFormSchema = z.object({ fullName, email, password: newPassword });
export type RegisterFormValues = z.infer<typeof registerFormSchema>;

export const forgotFormSchema = z.object({ email });
export type ForgotFormValues = z.infer<typeof forgotFormSchema>;

export const resetFormSchema = z.object({ password: newPassword });
export type ResetFormValues = z.infer<typeof resetFormSchema>;

export const profileFormSchema = z.object({ fullName });
export type ProfileFormValues = z.infer<typeof profileFormSchema>;

export const passwordFormSchema = z
  .object({ currentPassword: z.string().min(1, 'passwordRequired'), newPassword })
  .refine((v) => v.currentPassword !== v.newPassword, { path: ['newPassword'], message: 'passwordSame' });
export type PasswordFormValues = z.infer<typeof passwordFormSchema>;
