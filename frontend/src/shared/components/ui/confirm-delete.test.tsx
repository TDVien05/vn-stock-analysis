import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { ConfirmDelete } from './confirm-delete';

const confirmName = en.common.confirmDelete.confirm;
const cancelName = en.common.confirmDelete.cancel;

function setup(onConfirm: () => unknown) {
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <ConfirmDelete aria-label="Delete row" onConfirm={onConfirm}>
        Delete
      </ConfirmDelete>
    </NextIntlClientProvider>,
  );
  return screen.getByRole('button', { name: 'Delete row' });
}

describe('ConfirmDelete', () => {
  it('asks first, with the confirmation focused', async () => {
    const onConfirm = vi.fn();
    const trigger = setup(onConfirm);
    await userEvent.click(trigger);
    expect(onConfirm).not.toHaveBeenCalled();
    expect(screen.getByRole('button', { name: confirmName })).toHaveFocus();
  });

  it.each(['escape', 'cancel'])('returns focus to the trigger on %s without deleting', async (how) => {
    const onConfirm = vi.fn();
    setup(onConfirm);
    await userEvent.click(screen.getByRole('button', { name: 'Delete row' }));
    if (how === 'escape') await userEvent.keyboard('{Escape}');
    else await userEvent.click(screen.getByRole('button', { name: cancelName }));
    // The trigger is a new element once the question closes, so look it up again.
    await waitFor(() => expect(screen.getByRole('button', { name: 'Delete row' })).toHaveFocus());
    expect(onConfirm).not.toHaveBeenCalled();
  });

  it('calls onConfirm once even on a double click', async () => {
    const onConfirm = vi.fn(() => new Promise(() => {}));
    setup(onConfirm);
    await userEvent.click(screen.getByRole('button', { name: 'Delete row' }));
    await userEvent.dblClick(screen.getByRole('button', { name: confirmName }));
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });

  it('brings the trigger back with focus when the delete is rejected', async () => {
    const trigger = setup(vi.fn().mockRejectedValue(new Error('boom')));
    await userEvent.click(trigger);
    await userEvent.click(screen.getByRole('button', { name: confirmName }));
    await waitFor(() => expect(screen.getByRole('button', { name: 'Delete row' })).toHaveFocus());
  });
});
