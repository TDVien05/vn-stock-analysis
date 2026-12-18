'use client';

import { useMutation } from '@tanstack/react-query';
import { login, type LoginInput } from '../api/auth-api';
import { useAuthStore } from '../store/auth-store';

export function useLogin() {
  const setSession = useAuthStore((s) => s.setSession);
  return useMutation({
    mutationFn: (input: LoginInput) => login(input),
    onSuccess: setSession,
  });
}
