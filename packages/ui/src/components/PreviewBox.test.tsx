import { cleanup, render, screen } from '@testing-library/react';
import { Link2 } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { PreviewBox, SidebarItemPreview } from './PreviewBox';

afterEach(cleanup);

describe('PreviewBox', () => {
  it('is a figure named by its label', () => {
    render(<PreviewBox label="What they see">Paused.</PreviewBox>);
    expect(screen.getByRole('figure', { name: 'What they see' }).textContent).toContain('Paused.');
  });

  it('shows a sidebar link that cannot be followed', () => {
    render(<SidebarItemPreview label="In the sidebar" icon={Link2} itemLabel="Grafana" />);
    expect(screen.getByRole('figure', { name: 'In the sidebar' }).textContent).toContain('Grafana');
    expect(screen.queryByRole('link')).toBeNull();
  });
});
