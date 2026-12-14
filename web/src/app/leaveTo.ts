/** Sends the browser to the page of another site. */
export function leaveTo(url: string): void {
  window.location.assign(url);
}
