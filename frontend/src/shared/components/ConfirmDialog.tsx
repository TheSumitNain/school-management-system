import type { ReactNode } from "react";
import { Modal } from "./Modal";

type Props = {
  open: boolean;
  title: string;
  description: ReactNode;
  confirmLabel?: string;
  pending?: boolean;
  error?: string;
  onConfirm: () => void;
  onCancel: () => void;
};

export function ConfirmDialog({ open, title, description, confirmLabel = "Confirm", pending = false, error, onConfirm, onCancel }: Props) {
  return (
    <Modal open={open} title={title} description={description} onClose={onCancel} closeDisabled={pending}>
      {error && <p className="app-confirm-error" role="alert">{error}</p>}
      <div className="app-modal-actions">
        <button type="button" className="app-modal-cancel" onClick={onCancel} disabled={pending}>Cancel</button>
        <button type="button" className="app-modal-confirm" onClick={onConfirm} disabled={pending}>{pending ? "Please wait…" : confirmLabel}</button>
      </div>
    </Modal>
  );
}
