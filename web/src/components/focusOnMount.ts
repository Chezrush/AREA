/** Ref that moves focus to an element when it appears, so screen readers read the new content. */
export function focusOnMount(element: HTMLElement | null): void {
  element?.focus();
}
