declare module 'dompurify' {
  interface DOMPurify {
    sanitize(input: string, options?: Record<string, unknown>): string;
  }

  const DOMPurify: DOMPurify;
  export default DOMPurify;
}
