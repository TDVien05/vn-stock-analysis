'use client';

import { useTranslations } from 'next-intl';
import { useId } from 'react';
import { Label, Segmented, Select } from '@/shared/components/ui';
import { useSectors } from '../hooks/use-stocks';
import type { BoardCriteria } from '../types';

/** Exchange, stock or ETF, index basket and sector. */
export function FacetPicker({
  value,
  onChange,
}: {
  value: BoardCriteria;
  onChange: (v: BoardCriteria) => void;
}) {
  const t = useTranslations('stocks.catalog');
  const sectors = useSectors();
  const sectorId = useId();
  const set = (k: 'marketId' | 'groupId' | 'index' | 'sector') => (v: string) =>
    onChange({ ...value, [k]: v || undefined });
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
      {sectors.data && (
        <div className="flex items-center gap-2">
          <Label htmlFor={sectorId} className="text-xs text-text-muted">
            {t('sector')}
          </Label>
          <Select
            id={sectorId}
            value={value.sector ?? ''}
            onChange={(e) => set('sector')(e.target.value)}
            wrapperClassName="min-w-44"
            className="h-9"
          >
            <option value="">{t('allSectors')}</option>
            {/* a saved filter may name a sector a later import removed: keep it visible so it can be cleared */}
            {value.sector && !sectors.data.some((x) => x.sector === value.sector) && (
              <option value={value.sector}>{t('sectorOption', { sector: value.sector, count: 0 })}</option>
            )}
            {sectors.data.map((x) => (
              <option key={x.sector} value={x.sector}>
                {t('sectorOption', { sector: x.sector, count: x.count })}
              </option>
            ))}
          </Select>
        </div>
      )}
    </div>
  );
}
