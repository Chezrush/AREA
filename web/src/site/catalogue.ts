import type { ServiceDropProps } from '@area/ui';
import { parse } from 'yaml';
import type { Language } from '@/i18n/i18n';

type Words = Record<Language, string>;

/** An action or a reaction of a service, in the words of its manifest. */
interface Component {
  id: string;
  description: Words;
}

/** A service, as its manifest declares it (HOWTOCONTRIBUTE.md). */
export interface Service {
  id: string;
  name: Words;
  auth: { type: string };
  actions?: Component[];
  reactions?: Component[];
}

/** An official template of the Store, as its file declares it (docs/en/server/official-templates.md). */
export interface Template {
  category: string;
  color: NonNullable<ServiceDropProps['color']>;
  name: Words;
  summary: Words;
  /** What each step does, by the identifier of its node. */
  steps: Record<string, Words>;
  settings: { nodeId: string; param: string; suggestion?: Words }[];
  graph: {
    nodes: {
      id: string;
      kind: string;
      serviceId?: string;
      condition?: { compareTo: string };
    }[];
  };
}

const manifests = import.meta.glob<string>(
  '../../../server/internal/connector/providers/*/manifest.yaml',
  { query: '?raw', import: 'default', eager: true },
);
const templateFiles = import.meta.glob<Template>('../../../server/templates/*.json', {
  import: 'default',
  eager: true,
});

/** Every service of the server, by its identifier. */
export const services = new Map(
  Object.values(manifests)
    .map((text): Service => parse(text))
    .map((service) => [service.id, service]),
);

/** The services that a person connects an account to. */
export const connectedServices = [...services.values()].filter(({ auth }) => auth.type !== 'none');

/** Keeps a French sign on the line of its word: the files of the server use a plain space. */
const withSigns = (template: Template): Template =>
  JSON.parse(JSON.stringify(template).replace(/ (?=[:;?!»])|(?<=«) /g, '\u00a0'));

/** The official templates, by their address. */
export const templates = new Map(
  Object.entries(templateFiles).map(([path, template]) => [
    path.replace(/^.*\/|\.json$/g, ''),
    withSigns(template),
  ]),
);

// A path that no longer matches gives nothing, not an error, and the pages would be published empty.
if (services.size === 0 || templates.size === 0) {
  throw new Error('no manifest or no template of the server was found');
}

/** The template that has this address. */
export function templateOf(slug: string): Template {
  const template = templates.get(slug);
  if (!template) throw new Error(`no template ${slug} in server/templates`);
  return template;
}

/** The services of a template, in the order of its steps. */
export function servicesOf({ graph }: Template): Service[] {
  return graph.nodes.flatMap(({ serviceId }) => services.get(serviceId ?? '') ?? []);
}

/** What an action or a reaction does, in the words of its manifest. */
export function componentOf(serviceId: string, componentId: string) {
  const service = services.get(serviceId);
  const component = [...(service?.actions ?? []), ...(service?.reactions ?? [])].find(
    ({ id }) => id === componentId,
  );
  if (!service || !component) throw new Error(`no component ${serviceId}.${componentId}`);
  return { service, component };
}
