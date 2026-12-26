import { act, fireEvent, render, screen, within } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { GLOSSARY_GROUPS } from '../groups';
import { GlossaryView } from './glossary-view';

const ids = GLOSSARY_GROUPS.flatMap((g) => g.ids as readonly string[]);
const entry = (id: string) => messages.glossary[id as keyof typeof messages.glossary];

function renderView() {
  return render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <GlossaryView />
    </NextIntlClientProvider>,
  );
}

const input = () => screen.getByRole('searchbox');
const search = (q: string) => fireEvent.change(input(), { target: { value: q } });
const articles = () => Array.from(document.querySelectorAll('article'));
const status = () => screen.getByRole('status').textContent;

describe('glossary messages and groups', () => {
  it('lists every glossary entry exactly once, and only real entries', () => {
    expect(new Set(ids).size).toBe(ids.length);
    expect([...ids].sort()).toEqual(Object.keys(messages.glossary).sort());
  });
});

describe('GlossaryView', () => {
  let scrolled: Element[];
  const originalScroll = Element.prototype.scrollIntoView;

  beforeEach(() => {
    scrolled = [];
    Element.prototype.scrollIntoView = function (this: Element) {
      scrolled.push(this);
    };
  });

  afterEach(() => {
    Element.prototype.scrollIntoView = originalScroll;
    window.history.replaceState(null, '', '/');
  });

  it('shows a heading per group and an entry with title, body and formula where it has one', () => {
    renderView();
    expect(screen.getAllByRole('heading', { level: 2 })).toHaveLength(GLOSSARY_GROUPS.length);
    expect(articles()).toHaveLength(ids.length);
    expect(status()).toBe(`${ids.length} thuật ngữ`);

    for (const id of ids) {
      const el = document.getElementById(id);
      expect(el?.tagName).toBe('ARTICLE');
      expect(within(el!).getByRole('heading', { level: 3 })).toHaveTextContent(entry(id).title);
      expect(el).toHaveTextContent(entry(id).body);
      const { formula } = entry(id) as { formula?: string };
      if (formula) {
        expect(within(el!).getByText(formula)).toBeInTheDocument();
      } else {
        expect(within(el!).queryByText('Cách tính')).not.toBeInTheDocument();
      }
    }
  });

  it('finds terms ignoring case and Vietnamese accents, with đ typed as d', () => {
    renderView();
    search('von hoa');
    expect(document.getElementById('marketCap')).toBeInTheDocument();
    search('DUONG TIN HIEU');
    expect(document.getElementById('macdSignal')).toBeInTheDocument();
    search('Vốn Hóa');
    expect(document.getElementById('marketCap')).toBeInTheDocument();
  });

  it('updates the count, drops empty groups and their anchors', () => {
    renderView();
    search('rsi');
    expect(status()).toBe(`${articles().length} thuật ngữ`);
    expect(articles().length).toBeLessThan(ids.length);
    const nav = screen.getByRole('navigation', { name: 'Nhóm thuật ngữ' });
    expect(within(nav).getAllByRole('link')).toHaveLength(
      screen.getAllByRole('heading', { level: 2 }).length,
    );
    expect(screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)).not.toContain(
      messages.glossaryPage.groups.price,
    );
  });

  it('keeps every group nav anchor pointing at an existing element', () => {
    renderView();
    const nav = screen.getByRole('navigation', { name: 'Nhóm thuật ngữ' });
    const hrefs = within(nav)
      .getAllByRole('link')
      .map((a) => a.getAttribute('href'));
    expect(hrefs.length).toBe(GLOSSARY_GROUPS.length);
    for (const href of hrefs) {
      expect(href?.startsWith('#')).toBe(true);
      expect(document.getElementById(href!.slice(1))).toBeInTheDocument();
    }
  });

  it('shows the empty text for a search with no match', () => {
    renderView();
    search('zzqxw');
    expect(screen.getByText(messages.glossaryPage.empty)).toBeInTheDocument();
    expect(screen.queryAllByRole('heading', { level: 2 })).toHaveLength(0);
    expect(status()).toBe('0 thuật ngữ');
  });

  it('clears the search and scrolls to a hashed entry that the search hides', () => {
    renderView();
    search('rsi');
    expect(document.getElementById('vnindex')).not.toBeInTheDocument();

    act(() => {
      window.history.replaceState(null, '', '#vnindex');
      window.dispatchEvent(new HashChangeEvent('hashchange'));
    });

    expect(input()).toHaveValue('');
    expect(document.getElementById('vnindex')).toBeInTheDocument();
    expect(scrolled).toEqual([document.getElementById('vnindex')]);
  });
});
