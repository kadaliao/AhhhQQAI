import { useEffect } from "react";

export type ToastTone = "info" | "warning" | "error";

export type ToastItem = {
  id: string;
  message: string;
  tone?: ToastTone;
};

interface ToastProps {
  toast: ToastItem;
  onDismiss?: (id: string) => void;
  duration?: number;
}

function Toast({ toast, onDismiss, duration = 3200 }: ToastProps) {
  useEffect(() => {
    if (!onDismiss) {
      return;
    }
    const timer = window.setTimeout(() => onDismiss(toast.id), duration);
    return () => window.clearTimeout(timer);
  }, [duration, onDismiss, toast.id]);

  const toneClass = toast.tone ? `toast--${toast.tone}` : "toast--info";

  return (
    <div className={`toast ${toneClass}`} role="status" aria-live="polite">
      <span className="toast__message">{toast.message}</span>
      {onDismiss ? (
        <button
          type="button"
          className="toast__dismiss"
          aria-label="Dismiss"
          onClick={() => onDismiss(toast.id)}
        >
          ✕
        </button>
      ) : null}
    </div>
  );
}

interface ToastStackProps {
  toasts: ToastItem[];
  onDismiss?: (id: string) => void;
}

export function ToastStack({ toasts, onDismiss }: ToastStackProps) {
  if (!toasts.length) {
    return null;
  }
  return (
    <div className="toast-stack" role="region" aria-live="polite">
      {toasts.map((toast) => (
        <Toast key={toast.id} toast={toast} onDismiss={onDismiss} />
      ))}
    </div>
  );
}

export default Toast;
