import { apiFetch } from '@/shared/lib/http-client';
import { authOptionsSchema, authResponseSchema, userSchema, type AuthResponse, type User } from '../types';

export interface LoginInput {
  email: string;
  password: string;
}

export function login(input: LoginInput): Promise<AuthResponse> {
  return apiFetch('/auth/login', { method: 'POST', body: input, schema: authResponseSchema, auth: false });
}

/** Uses the httpOnly refresh cookie; the browser sends it automatically. */
export function refresh(): Promise<AuthResponse> {
  return apiFetch('/auth/refresh', { method: 'POST', schema: authResponseSchema, auth: false });
}

export function logout(): Promise<void> {
  return apiFetch('/auth/logout', { method: 'POST', auth: false });
}

export function me(): Promise<User> {
  return apiFetch('/auth/me', { schema: userSchema });
}

/** What the sign-in pages may offer: open sign-up, and reset by email when a mail server is set. */
export function authOptions(signal?: AbortSignal) {
  return apiFetch('/auth/options', { schema: authOptionsSchema, auth: false, signal });
}

export function registerAccount(input: LoginInput & { fullName: string }): Promise<AuthResponse> {
  return apiFetch('/auth/register', { method: 'POST', body: input, schema: authResponseSchema, auth: false });
}

export function forgotPassword(input: { email: string; locale: string }): Promise<void> {
  return apiFetch('/auth/password/forgot', { method: 'POST', body: input, auth: false });
}

export function resetPassword(input: { token: string; password: string }): Promise<void> {
  return apiFetch('/auth/password/reset', { method: 'POST', body: input, auth: false });
}

export function updateProfile(input: { fullName: string }): Promise<User> {
  return apiFetch('/auth/me', { method: 'PATCH', body: input, schema: userSchema });
}

/** Signs out every other device; the answer is a new session for this one. */
export function changePassword(input: { currentPassword: string; newPassword: string }): Promise<AuthResponse> {
  return apiFetch('/auth/password', { method: 'POST', body: input, schema: authResponseSchema });
}
