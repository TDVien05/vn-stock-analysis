'use client';

import { useEffect } from 'react';
import { installAuthBridge, refreshSession } from '../session';
import { useAuthStore } from '../store/auth-store';

installAuthBridge();

/** On first load the access token is gone (memory only), so try to restore it from the refresh cookie. */
export function AuthBootstrap() {
  useEffect(() => {
    if (useAuthStore.getState().status === 'unknown') void refreshSession();
  }, []);
  return null;
}
