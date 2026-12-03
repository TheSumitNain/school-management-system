import { RefreshCw } from "lucide-react";

type Props = {
  onClick: () => void;
  disabled?: boolean;
  loading?: boolean;
  className?: string;
  label?: string;
};

export function StaffRefreshButton({ onClick, disabled = false, loading = false, className = "", label = "Refresh" }: Props) {
  return (
    <button
      type="button"
      className={`staff-refresh-button ${className}`.trim()}
      onClick={onClick}
      disabled={disabled || loading}
      aria-label={loading ? "Refreshing" : label}
      aria-busy={loading}
    >
      <RefreshCw size={15} aria-hidden="true" className={loading ? "staff-refresh-button-icon is-spinning" : "staff-refresh-button-icon"} />
      <span>{loading ? "Refreshing…" : label}</span>
    </button>
  );
}
