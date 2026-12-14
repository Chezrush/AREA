/** A logged-in user, as the API describes it. */
export const ada = {
  id: '0193c1de-0000-7000-8000-000000000001',
  email: 'ada@example.com',
  emailConfirmed: true,
  createdAt: '2026-12-13T10:00:00Z',
};

const text = (en: string, fr = en) => ({ en, fr });
const component = (id: string, description: object, properties = {}, outputs = {}) => ({
  id,
  description,
  params: { type: 'object', required: Object.keys(properties), properties },
  outputs,
});

/** Service that no provider of the product has: a page can only know it from the server. */
export const weather = {
  id: 'weather',
  name: text('Weather', 'Météo'),
  description: text('Follow the sky', 'Suivre le ciel'),
  auth: { type: 'none' },
  actions: [
    component(
      'rain',
      text('It starts to rain', 'Il commence à pleuvoir'),
      {},
      { city: { type: 'string', sample: 'Paris' } },
    ),
  ],
  reactions: [],
};
/** Second invented service, which needs an account. */
export const lamp = {
  id: 'lamp',
  name: text('Lamp', 'Lampe'),
  auth: { type: 'oauth2' },
  actions: [],
  reactions: [
    component('light', text('Light the lamp', 'Allumer la lampe'), {
      colour: { type: 'string', label: text('Colour', 'Couleur') },
    }),
  ],
};

/** Answer of `/about.json` that declares these services. */
export const about =
  (services: object[], schema_version = 1) =>
  () =>
    Response.json({ schema_version, catalog_version: 'v1', services });
