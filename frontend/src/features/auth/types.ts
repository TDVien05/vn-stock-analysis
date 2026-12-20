import { z } from 'zod';

export const userSchema = z.object({
  id: z.string(),
  email: z.string(),
  fullName: z.string(),
  role: z.enum(['user', 'admin']),
  // False for accounts made through Google until a password is set; tolerant of older answers.
  hasPassword: z.boolean().default(true),
});
export type User = z.infer<typeof userSchema>;

export const authResponseSchema = z.object({
  accessToken: z.string().min(1),
  tokenType: z.literal('Bearer'),
  expiresAt: z.string(),
  user: userSchema,
});
export type AuthResponse = z.infer<typeof authResponseSchema>;

export const authOptionsSchema = z.object({
  registration: z.boolean(),
  passwordReset: z.boolean(),
  google: z.boolean().default(false),
});
