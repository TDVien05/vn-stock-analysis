import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/en.json';
import { QuickSearch } from './quick-search';

const push = vi.hoisted(() => vi.fn());
vi.mock('@/i18n/navigation', () => ({ useRouter: () => ({ push }) }));
vi.mock('@/features/stocks', () => ({
  useCatalog: ({ q }: { q: string }) => ({
    data: { items: q === 'hp' ? [{ symbol: 'HPG', shortName: 'Hoa Phat' }, { symbol: 'HPX', shortName: 'Hai Phat' }] : [] },
  }),
}));

it('finds a symbol with the keyboard and opens it', async () => {
  render(
    <NextIntlClientProvider locale="en" messages={messages}>
      <QuickSearch />
    </NextIntlClientProvider>,
  );
  const box = screen.getByRole('combobox');
  await userEvent.type(box, 'hp');
  expect(await screen.findAllByRole('option')).toHaveLength(2);
  await userEvent.keyboard('{ArrowDown}');
  expect(screen.getByRole('option', { name: /HPX/ })).toHaveAttribute('aria-selected', 'true');
  await userEvent.keyboard('{Enter}');
  expect(push).toHaveBeenCalledWith('/stocks/HPX');
  expect(box).toHaveValue('');

  await userEvent.type(box, 'zz');
  expect(await screen.findByText('No matching symbol.')).toBeInTheDocument();
  await userEvent.keyboard('{Escape}');
  expect(box).toHaveAttribute('aria-expanded', 'false');
});
