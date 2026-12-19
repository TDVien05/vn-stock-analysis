'use client';

import { useTranslations } from 'next-intl';
import { useEffect, useState } from 'react';
import { Input, Panel } from '@/shared/components/ui';
import type { BoardCriteria } from '../types';
import { BoardResults } from './board-results';
import { FacetPicker } from './facet-picker';

/** The whole listing (HOSE, HNX, UPCOM stocks and ETFs) with prices. Opening a symbol starts tracking it. */
export function CatalogSearch() {
  const t = useTranslations('stocks.catalog');
  const [text, setText] = useState('');
  const [q, setQ] = useState('');
  const [criteria, setCriteria] = useState<BoardCriteria>({});

  // Debounce typing so each keystroke does not become a request.
  useEffect(() => {
    const id = setTimeout(() => setQ(text.trim()), 250);
    return () => clearTimeout(id);
  }, [text]);

  return (
    <Panel title={t('title')}>
      <div className="mt-3 space-y-3">
        <Input
          type="search"
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder={t('placeholder')}
          aria-label={t('placeholder')}
          maxLength={60}
          autoComplete="off"
        />
        <FacetPicker value={criteria} onChange={setCriteria} />
      </div>
      <BoardResults criteria={criteria} q={q} />
      <p className="mt-3 text-xs text-text-muted">{t('hint')}</p>
    </Panel>
  );
}
