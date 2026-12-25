import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { answerApi, problem } from '@/test/fetchMock';
import { about, ada, lamp, weather } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

const me = { '/v1/auth/me': () => Response.json(ada) };
const routes = { ...me, '/about.json': about([weather, lamp]) };
const created = () => Response.json({ id: 'w1', name: 'Rainy days' }, { status: 201 });
const keysOf = (requests: Request[]) =>
  requests
    .filter(({ method }) => method === 'POST')
    .map(({ headers }) => headers.get('Idempotency-Key'));
const steps = () => screen.getAllByRole('heading', { level: 2 }).map((title) => title.textContent);
const choices = () =>
  screen.getAllByRole('button', { name: /Do this/ }).map((button) => button.textContent);
const button = (name: string) => screen.getByRole('button', { name });

async function openBuilder() {
  renderAt('/workflows/new');
  await screen.findByRole('heading', { level: 2, name: 'Trigger' });
  return userEvent.setup();
}

async function choose(user: ReturnType<typeof userEvent.setup>, step: string, option: string) {
  const card = within(screen.getByRole('region', { name: step }));
  await user.click(card.getByRole('button', { name: /When this happens|Do this/ }));
  await user.click(screen.getByRole('option', { name: option }));
}

describe('BuilderPage', () => {
  beforeEach(() => {
    answerApi(routes);
  });

  it('starts with a trigger and one reaction, both to be chosen', async () => {
    await openBuilder();

    expect(steps()).toEqual(['Trigger', 'Reaction 1']);
    expect(screen.getByText('Choose an action')).toBeInTheDocument();
    expect(screen.getByText('Choose a reaction')).toBeInTheDocument();
    await waitFor(() => expect(document.title).toBe('New workflow · AREA'));
  });

  it('offers the actions and the reactions of the catalogue, under their service', async () => {
    const user = await openBuilder();

    await choose(user, 'Trigger', 'It starts to rain');
    await choose(user, 'Reaction 1', 'Light the lamp');

    expect(button('Weather · It starts to rain When this happens')).toBeInTheDocument();
    expect(button('Lamp · Light the lamp Do this')).toBeInTheDocument();
  });

  it('adds, moves and removes reactions with the keyboard, and keeps focus on them', async () => {
    const user = await openBuilder();
    await choose(user, 'Reaction 1', 'Light the lamp');

    button('Add a reaction after: Trigger').focus();
    await user.keyboard('{Enter}');
    expect(steps()).toEqual(['Trigger', 'Reaction 1', 'Reaction 2']);
    expect(choices()).toEqual(['Choose a reaction▾', 'Lamp · Light the lamp▾']);
    expect(screen.getByRole('heading', { name: 'Reaction 1' })).toHaveFocus();
    expect(screen.getByText('Step added: Reaction 1.')).toBeInTheDocument();

    button('Move up: Reaction 2').focus();
    await user.keyboard('{Enter}');
    expect(choices()).toEqual(['Lamp · Light the lamp▾', 'Choose a reaction▾']);
    // The step is now the first one: it has no "Move up" button any more.
    expect(button('Move down: Reaction 1')).toHaveFocus();
    expect(screen.getByText('Step moved: Reaction 1.')).toBeInTheDocument();

    button('Remove: Reaction 1').focus();
    await user.keyboard('{Enter}');
    expect(choices()).toEqual(['Choose a reaction▾']);
    expect(screen.getByRole('heading', { name: 'Reaction 1' })).toHaveFocus();

    await user.keyboard('{Tab}{Tab}{Enter}');
    expect(steps()).toEqual(['Trigger']);
    expect(screen.getByRole('heading', { name: 'Trigger' })).toHaveFocus();
  });

  it('asks for the parameters of a step, and keeps their values when it moves', async () => {
    const user = await openBuilder();
    expect(screen.queryByRole('textbox', { name: 'Colour' })).not.toBeInTheDocument();

    await choose(user, 'Reaction 1', 'Light the lamp');
    await user.type(screen.getByRole('textbox', { name: 'Colour' }), 'blue');
    await user.click(button('Add a reaction after: Reaction 1'));
    await user.click(button('Move down: Reaction 1'));

    const moved = within(screen.getByRole('region', { name: 'Reaction 2' }));
    expect(moved.getByRole('textbox', { name: 'Colour' })).toHaveValue('blue');
  });

  it('tests data of an earlier step, and asks for a value only when the comparison needs one', async () => {
    const user = await openBuilder();
    await user.click(button('Add a condition'));
    expect(screen.getByRole('heading', { name: 'Condition' })).toHaveFocus();
    expect(screen.queryByRole('button', { name: 'Add a condition' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Choose the trigger first/ })).toBeInTheDocument();

    await choose(user, 'Trigger', 'It starts to rain');
    await user.click(screen.getByRole('button', { name: /Choose the data to test/ }));
    await user.click(screen.getByRole('option', { name: 'city' }));
    expect(screen.getByRole('button', { name: /Trigger · city/ })).toBeInTheDocument();
    await user.type(screen.getByRole('textbox', { name: 'Value to compare to' }), 'Paris');

    await user.click(screen.getByRole('button', { name: /Comparison/ }));
    await user.click(screen.getByRole('option', { name: 'exists' }));
    expect(screen.queryByRole('textbox', { name: 'Value to compare to' })).not.toBeInTheDocument();
  });

  it('fills the branches with the keyboard, and keeps their reactions without the condition', async () => {
    const user = await openBuilder();
    await user.click(button('Add a condition'));

    button('Add a reaction first: If no').focus();
    await user.keyboard('{Enter}');
    expect(screen.getByRole('heading', { name: 'If no: reaction 1' })).toHaveFocus();
    expect(
      within(screen.getByRole('region', { name: 'If yes' })).queryByRole('listitem'),
    ).toBeNull();
    await choose(user, 'If no: reaction 1', 'Light the lamp');

    button('Remove the condition').focus();
    await user.keyboard('{Enter}');
    expect(screen.getByRole('heading', { name: 'Reaction 1' })).toHaveFocus();
    const kept = within(screen.getByRole('region', { name: 'Reaction 2' }));
    expect(kept.getByRole('button', { name: /Light the lamp/ })).toBeInTheDocument();
  });

  it('saves the workflow, then says so in the list of workflows', async () => {
    const requests = answerApi({
      ...routes,
      'POST /v1/workflows': created,
      'GET /v1/workflows': () => Response.json({ items: [] }),
    });
    const user = await openBuilder();
    await user.type(screen.getByRole('textbox', { name: 'Workflow name' }), 'Rainy days');
    await choose(user, 'Trigger', 'It starts to rain');
    await choose(user, 'Reaction 1', 'Light the lamp');
    await user.type(screen.getByRole('textbox', { name: 'Colour' }), 'blue');
    await user.click(button('Save'));

    expect(await screen.findByRole('heading', { name: 'My workflows' })).toHaveFocus();
    expect(screen.getByText('The workflow "Rainy days" is saved and enabled.')).toBeInTheDocument();
    expect(await requests.find(({ method }) => method === 'POST')?.json()).toEqual({
      name: 'Rainy days',
      graph: {
        nodes: [
          { id: 'trigger', kind: 'trigger', serviceId: 'weather', componentId: 'rain', params: {} },
          {
            id: '1',
            kind: 'reaction',
            serviceId: 'lamp',
            componentId: 'light',
            params: { colour: 'blue' },
          },
        ],
        edges: [{ from: 'trigger', to: '1', branch: 'next' }],
      },
    });
  });

  it('puts each error of the server under its field, until its value changes', async () => {
    answerApi({
      ...routes,
      'POST /v1/workflows': problem(422, 'request.validation_failed', [
        { field: '/name', code: 'validation.required', message: '' },
        { field: '/graph/nodes/0/serviceId', code: 'validation.required', message: '' },
        { field: '/graph/nodes/0/componentId', code: 'validation.required', message: '' },
        { field: '/graph/nodes/1/params/colour', code: 'template.syntax', message: '' },
        { field: '/graph/nodes', code: 'validation.required', message: '' },
      ]),
    });
    const user = await openBuilder();
    await choose(user, 'Reaction 1', 'Light the lamp');
    await user.type(screen.getByRole('textbox', { name: 'Colour' }), '{{{{ x');
    await user.click(button('Save'));

    expect(await screen.findByRole('alert')).toHaveTextContent(/needs at least one reaction/);
    const name = screen.getByRole('textbox', { name: 'Workflow name' });
    expect(name).toHaveFocus();
    expect(name).toHaveAccessibleDescription(/Fill in this field/);
    expect(button('Choose an action When this happens')).toHaveAccessibleDescription(
      /Fill in this field/,
    );
    const colour = screen.getByRole('textbox', { name: 'Colour' });
    expect(colour).toHaveAccessibleDescription(/Use this form: \{\{ trigger\.title \}\}/);

    await user.type(name, 'Rainy days');
    expect(name).not.toBeInvalid();
    expect(colour).toBeInvalid();
  });

  it('keeps the draft and the same key when the server cannot be reached', async () => {
    const requests = answerApi({
      ...routes,
      'POST /v1/workflows': problem(503, 'server.unavailable'),
    });
    const user = await openBuilder();
    const name = screen.getByRole('textbox', { name: 'Workflow name' });
    await user.type(name, 'Rainy days');

    await user.click(button('Save'));
    expect(await screen.findByRole('alert')).toHaveTextContent(/not available right now/);
    await user.click(button('Save'));
    await vi.waitFor(() => expect(keysOf(requests)).toHaveLength(2));
    await screen.findByRole('alert');
    expect(name).toHaveValue('Rainy days');
    await user.type(name, '!');
    await user.click(button('Save'));
    await vi.waitFor(() => expect(keysOf(requests)).toHaveLength(3));

    const [first, again, changed] = keysOf(requests);
    expect(first).toBeTruthy();
    expect(again).toBe(first);
    expect(changed).not.toBe(first);
  });

  it('accepts five reactions', async () => {
    const user = await openBuilder();
    for (const position of [1, 2, 3, 4]) {
      await user.click(button(`Add a reaction after: Reaction ${position}`));
    }

    expect(steps()).toHaveLength(6);
  });

  it('explains that the catalogue cannot be loaded', async () => {
    answerApi({ ...me, '/about.json': problem(503, 'server.unavailable') });
    renderAt('/workflows/new');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
      /not available right now/,
    );
    expect(screen.queryByRole('heading', { level: 2 })).not.toBeInTheDocument();
  });
});
