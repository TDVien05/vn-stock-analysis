import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { ScrollTable } from './scroll-table';

describe('ScrollTable', () => {
  it('is a labelled region that can be reached by keyboard', () => {
    render(
      <ScrollTable label="Bảng giá">
        <table />
      </ScrollTable>,
    );
    const region = screen.getByRole('region', { name: 'Bảng giá' });
    expect(region).toHaveAttribute('tabindex', '0');
    region.focus();
    expect(region).toHaveFocus();
  });
});
