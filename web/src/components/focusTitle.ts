/** Moves focus to the heading of the page, so that screen readers read what has just appeared. */
export function focusTitle(): void {
  const title = document.querySelector<HTMLElement>('h1');
  if (!title) return;
  title.tabIndex = -1;
  title.focus();
}
