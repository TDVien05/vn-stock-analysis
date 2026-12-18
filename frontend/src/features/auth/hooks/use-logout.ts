'use client';

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { logout } from '../api/auth-api';
import { useAuthStore } from '../store/auth-store';

export function useLogout() {
  const clear = useAuthStore((s) => s.clear);
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: logout,
    // Sign out locally even if the request fails.
    onSettled: () => {
      clear();
      queryClient.clear();
    },
  });
}
