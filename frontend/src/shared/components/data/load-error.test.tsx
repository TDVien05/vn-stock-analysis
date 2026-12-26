import { render, renderHook, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { LoadError, useLoadError } from './load-error';

type Q = { data: unknown; error: Error | null; errorUpdatedAt: number };
const failed: Q = { data: undefined, error: new Error('boom'), errorUpdatedAt: 1 };
const ok: Q = { data: [1], error: null, errorUpdatedAt: 2 };

describe('LoadError', () => {
  it('is an alert whose retry calls onRetry', async () => {
    const onRetry = vi.fn();
    render(
      <NextIntlClientProvider locale="en" messages={en}>
        <LoadError retrying={false} onRetry={onRetry} />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('alert')).toHaveTextContent(en.common.loadError.message);
    await userEvent.click(screen.getByRole('button', { name: en.common.loadError.retry }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it('marks retry as aria-disabled while retrying and ignores the click', async () => {
    const onRetry = vi.fn();
    render(
      <NextIntlClientProvider locale="en" messages={en}>
        <LoadError retrying onRetry={onRetry} />
      </NextIntlClientProvider>,
    );
    const retry = screen.getByRole('button', { name: en.common.loadError.retry });
    expect(retry).toHaveAttribute('aria-disabled', 'true');
    await userEvent.click(retry);
    expect(onRetry).not.toHaveBeenCalled();
  });
});

describe('useLoadError', () => {
  it('keeps the error while the query tries again, and is null once data exists', () => {
    const { result, rerender } = renderHook(({ q }: { q: Q }) => useLoadError(q), { initialProps: { q: failed } });
    expect(result.current).toBe(failed.error);
    // A refetch: the error is still there, the status is back to loading.
    rerender({ q: { data: undefined, error: null, errorUpdatedAt: 1 } });
    expect(result.current).toBe(failed.error);
    rerender({ q: ok });
    expect(result.current).toBeNull();
  });
});
