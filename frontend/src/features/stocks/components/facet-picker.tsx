'use client';

import { useTranslations } from 'next-intl';
import { Segmented } from '@/shared/components/ui';
import type { BoardCriteria } from '../types';

/** Exchange, stock or ETF, and index basket. */
export function FacetPicker({ value, onChange }: { value: BoardCriteria; onChange: (v: BoardCriteria) => void }) {
  const t = useTranslations('stocks.catalog');
  const set = (k: 'marketId' | 'groupId' | 'index') => (v: string) => onChange({ ...value, [k]: v || undefined });
  return (
    <div className="flex flex-wrap gap-x-3 gap-y-2">
      <Segmented
        label={t('exchange')}
        value={value.marketId ?? ''}
        onChange={set('marketId')}
        options={[
          { value: '', label: t('all') },
          { value: 'STO', label: 'HOSE' },
          { value: 'STX', label: 'HNX' },
          { value: 'UPX', label: 'UPCOM' },
        ]}
      />
      <Segmented
        label={t('kind')}
        value={value.groupId ?? ''}
        onChange={set('groupId')}
        options={[
          { value: '', label: t('all') },
          { value: 'ST', label: t('stock') },
          { value: 'EF', label: 'ETF' },
        ]}
      />
      <Segmented
        label={t('basket')}
        value={value.index ?? ''}
        onChange={set('index')}
        options={[
          { value: '', label: t('all') },
          { value: 'VN30', label: 'VN30' },
          { value: 'VN100', label: 'VN100' },
          { value: 'HNX30', label: 'HNX30' },
        ]}
      />
    </div>
  );
}
