import { Check, CircleCheck, type LucideIcon, Minus } from 'lucide-react';
import { Icon } from './Icon';
import { StatusBadge } from './StatusBadge';

/** One thing a role may or may not do. */
export interface Permission {
  id: string;
  label: string;
  /** Ids of the roles that have it. */
  roles: readonly string[];
}

/** Props of {@link PermissionMatrix}. */
export interface PermissionMatrixProps {
  label: string;
  /** Head of the first column. */
  permissionLabel: string;
  /** `icon` is drawn above the name of the role. */
  roles: readonly { id: string; label: string; icon?: LucideIcon }[];
  /** A group without a label has no heading line. */
  groups: readonly { label?: string; permissions: readonly Permission[] }[];
  yesLabel: string;
  noLabel: string;
  /**
   * "admin" answers yes with a badge in words; "app" with a ticked circle, and writes the
   * permissions in strong ink.
   */
  variant?: 'admin' | 'app';
}

const head = 'px-2 py-[10px] type-caption font-bold text-ink-2';

/** What each role can do, permission by permission. It scrolls sideways on a narrow screen. */
export function PermissionMatrix({
  label,
  permissionLabel,
  roles,
  groups,
  yesLabel,
  noLabel,
  variant = 'admin',
}: PermissionMatrixProps) {
  return (
    <section
      aria-label={label}
      // biome-ignore lint/a11y/noNoninteractiveTabindex: a box that scrolls must be reachable.
      tabIndex={0}
      className="max-w-full overflow-x-auto rounded-[28px] bg-s1 px-3 py-[6px] text-ink"
    >
      <table className="w-full border-collapse text-left text-[0.9375rem]">
        <caption className="sr-only">{label}</caption>
        <thead>
          <tr>
            <th scope="col" className={`${head} px-3`}>
              {permissionLabel}
            </th>
            {roles.map((role) => (
              <th key={role.id} scope="col" className={`${head} text-center`}>
                {role.icon && (
                  <span className="mb-1 flex justify-center">
                    <Icon icon={role.icon} />
                  </span>
                )}
                {role.label}
              </th>
            ))}
          </tr>
        </thead>
        {groups.map((group) => (
          <tbody key={group.label ?? group.permissions[0]?.id}>
            {group.label !== undefined && (
              <tr>
                <th
                  scope="rowgroup"
                  colSpan={roles.length + 1}
                  className="border-b border-line px-3 pt-4 pb-[6px] text-[0.75rem] leading-none font-bold tracking-[0.06em] text-ink-2 uppercase"
                >
                  {group.label}
                </th>
              </tr>
            )}
            {group.permissions.map((permission) => (
              <tr key={permission.id} className="border-b border-line">
                <th
                  scope="row"
                  className={`min-w-[14em] px-3 py-[11px] ${
                    variant === 'app' ? 'type-body-strong' : 'type-caption font-semibold text-ink-2'
                  }`}
                >
                  {permission.label}
                </th>
                {roles.map((role) => (
                  <td key={role.id} className="px-2 py-[11px] text-center">
                    {permission.roles.includes(role.id) ? (
                      variant === 'app' ? (
                        <span className="inline-flex text-success">
                          <Icon icon={CircleCheck} label={yesLabel} />
                        </span>
                      ) : (
                        <StatusBadge kind="ok" icon={Check} label={yesLabel} />
                      )
                    ) : (
                      <span className="inline-flex text-ink-2">
                        <Icon icon={Minus} size="sm" label={noLabel} />
                      </span>
                    )}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        ))}
      </table>
    </section>
  );
}
