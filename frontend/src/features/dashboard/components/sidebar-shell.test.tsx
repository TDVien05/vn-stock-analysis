import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import type { ComponentProps } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { SidebarShell } from './sidebar-shell';

vi.mock('@/features/auth', () => ({ useSession: () => ({ user: null }) }));
vi.mock('@/i18n/navigation', () => ({
  usePathname: () => '/stocks',
  Link: (p: ComponentProps<'a'>) => <a {...p} />,
}));
vi.mock('./quick-search', () => ({
  QuickSearch: ({ focusOnMount }: { focusOnMount?: boolean }) => (
    <input aria-label="search box" autoFocus={focusOnMount} />
  ),
}));

function renderShell(initialCollapsed: boolean) {
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <SidebarShell initialCollapsed={initialCollapsed} brand="Brand" account="Wide" accountCompact="Narrow" tools={null}>
        <main />
      </SidebarShell>
    </NextIntlClientProvider>,
  );
}

// jsdom has no layout, so offsetParent is always null. A visible aside has one.
const realOffsetParent = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetParent');
function showLayout(visible: boolean) {
  Object.defineProperty(HTMLElement.prototype, 'offsetParent', {
    configurable: true,
    get: () => (visible ? document.body : null),
  });
}

afterEach(() => {
  if (realOffsetParent) Object.defineProperty(HTMLElement.prototype, 'offsetParent', realOffsetParent);
  else delete (HTMLElement.prototype as { offsetParent?: unknown }).offsetParent;
});

describe('SidebarShell', () => {
  it('folds to icons, keeps link names for screen readers, and remembers the choice', async () => {
    render(
      <NextIntlClientProvider locale="vi" messages={messages}>
        <SidebarShell initialCollapsed={false} brand="Brand" account="Wide" accountCompact="Narrow" tools={null}>
          <main />
        </SidebarShell>
      </NextIntlClientProvider>,
    );
    expect(screen.getByText('Brand')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Thu gọn thanh bên' }));

    expect(screen.getByText('Narrow')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Cổ phiếu' })).toHaveAttribute('title', 'Cổ phiếu');
    expect(screen.queryByLabelText('search box')).not.toBeInTheDocument();
    expect(document.cookie).toContain('sidebar-collapsed=1');

    // The search icon asks for the full width back.
    await userEvent.click(screen.getByRole('button', { name: 'Tìm mã, công ty' }));
    expect(screen.getByLabelText('search box')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Thu gọn thanh bên' })).toHaveAttribute('aria-expanded', 'true');
    expect(document.cookie).toContain('sidebar-collapsed=0');
  });

  it('expands and focuses the search from the search icon', async () => {
    renderShell(true);
    await userEvent.click(screen.getByRole('button', { name: 'Tìm mã, công ty' }));
    expect(screen.getByLabelText('search box')).toHaveFocus();
  });

  it('expands and focuses the search on Ctrl+K while folded and on screen', async () => {
    showLayout(true);
    renderShell(true);
    await userEvent.keyboard('{Control>}k{/Control}');
    expect(screen.getByLabelText('search box')).toHaveFocus();
  });

  it('ignores Ctrl+K while the sidebar is not on screen', () => {
    showLayout(false);
    renderShell(true);
    fireEvent.keyDown(document, { key: 'k', ctrlKey: true });
    expect(screen.queryByLabelText('search box')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Mở rộng thanh bên' })).toBeInTheDocument();
  });

  it('does not focus the search when expanded by the chevron', async () => {
    renderShell(true);
    await userEvent.click(screen.getByRole('button', { name: 'Mở rộng thanh bên' }));
    expect(screen.getByLabelText('search box')).not.toHaveFocus();
  });
});
