export interface Toast {
  id: string;
  kind: 'success' | 'error' | 'info';
  text: string;
  loading?: boolean;
  actionLabel?: string;
  action?: () => void | Promise<void>;
}
