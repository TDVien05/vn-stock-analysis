'use client';

import { useQuery } from '@tanstack/react-query';
import { authOptions } from '../api/auth-api';

/** Whether sign-up is open and whether a password can be reset by email. */
export function useAuthOptions() {
  return useQuery({
    queryKey: ['auth-options'],
    queryFn: ({ signal }) => authOptions(signal),
    staleTime: 5 * 60_000,
  });
}
