import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Select } from './select';

describe('Select', () => {
  it('is reachable by an external label', () => {
    render(
      <>
        <label htmlFor="period">Kỳ</label>
        <Select id="period" defaultValue="1D">
          <option value="1D">1 ngày</option>
          <option value="1W">1 tuần</option>
        </Select>
      </>,
    );
    expect(screen.getByLabelText('Kỳ')).toHaveValue('1D');
  });

  it('calls onChange with the newly selected value', async () => {
    const onChange = vi.fn();
    render(
      <>
        <label htmlFor="period">Kỳ</label>
        <Select id="period" defaultValue="1D" onChange={onChange}>
          <option value="1D">1 ngày</option>
          <option value="1W">1 tuần</option>
        </Select>
      </>,
    );
    await userEvent.selectOptions(screen.getByLabelText('Kỳ'), '1W');
    expect(onChange).toHaveBeenCalledTimes(1);
    expect(onChange.mock.calls[0][0].target.value).toBe('1W');
  });

  it('sets aria-invalid only when invalid', () => {
    const { rerender } = render(
      <>
        <label htmlFor="period">Kỳ</label>
        <Select id="period" defaultValue="1D" />
      </>,
    );
    expect(screen.getByLabelText('Kỳ')).not.toHaveAttribute('aria-invalid');

    rerender(
      <>
        <label htmlFor="period">Kỳ</label>
        <Select id="period" defaultValue="1D" invalid />
      </>,
    );
    expect(screen.getByLabelText('Kỳ')).toHaveAttribute('aria-invalid', 'true');
  });

  it('hides the chevron from assistive tech', () => {
    const { container } = render(
      <Select aria-label="Kỳ" defaultValue="1D">
        <option value="1D">1 ngày</option>
      </Select>,
    );
    const chevron = container.querySelector('svg');
    expect(chevron).not.toBeNull();
    expect(chevron).toHaveAttribute('aria-hidden', 'true');
  });
});
