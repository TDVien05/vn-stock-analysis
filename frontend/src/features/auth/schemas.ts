import { z } from 'zod';

/** Messages are i18n keys under `auth.validation`, translated in the form. */
export const loginFormSchema = z.object({
  email: z.string().trim().min(1, 'emailRequired').pipe(z.email('emailInvalid')),
  password: z.string().min(1, 'passwordRequired'),
});

export type LoginFormValues = z.infer<typeof loginFormSchema>;
