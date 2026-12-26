import { render, screen } from '@testing-library/react';
import { createRef } from 'react';
import { describe, expect, it } from 'vitest';
import { Notice } from './notice';

describe('Notice', () => {
  it('announces a danger as an alert', () => {
    render(<Notice kind="danger">Could not load the reading.</Notice>);
    expect(screen.getByRole('alert')).toHaveTextContent('Could not load the reading.');
  });

  it.each(['warning', 'success'] as const)('announces a %s as a status, with readable text', (kind) => {
    render(<Notice kind={kind}>Prices are older than today.</Notice>);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Prices are older than today.');
  });

  it('passes extra props and the ref to the box', () => {
    const ref = createRef<HTMLDivElement>();
    render(
      <Notice kind="success" ref={ref} tabIndex={-1}>
        Saved.
      </Notice>,
    );
    const box = screen.getByRole('status');
    expect(box).toHaveAttribute('tabindex', '-1');
    expect(ref.current).toBe(box);
  });
});
