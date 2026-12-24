import { FileText, FileX, Upload } from 'lucide-react';
import { Button, DropZone, FileTrigger, Text } from 'react-aria-components';
import { Button as ActionButton } from './Button';
import { Icon } from './Icon';
import { ServiceDrop } from './ServiceDrop';

/** Props of {@link FileDrop}. */
export interface FileDropProps {
  /** Such as "Drop an .area.json file". */
  label: string;
  /** Such as "or click to choose it". */
  hint: string;
  /** Extensions or MIME types that can be chosen. The server still checks the file. */
  accept?: string[];
  onSelect: (file: File) => void;
  /** A dropped file that `accept` refuses, to say why. */
  onReject?: (file: File) => void;
}

/** The same rules as the file chooser: an extension, a MIME type or a family such as "image/*". */
function isAccepted(file: File, accept: readonly string[]) {
  return accept.some((rule) => {
    if (rule.startsWith('.')) return file.name.toLowerCase().endsWith(rule.toLowerCase());
    return rule.endsWith('/*') ? file.type.startsWith(rule.slice(0, -1)) : file.type === rule;
  });
}

/** A zone that takes one file, dropped or chosen. */
export function FileDrop({ label, hint, accept, onSelect, onReject }: FileDropProps) {
  return (
    <DropZone
      onDrop={async (event) => {
        const item = event.items.find((dropped) => dropped.kind === 'file');
        if (item?.kind !== 'file') return;
        const file = await item.getFile();
        if (!accept || isAccepted(file, accept)) onSelect(file);
        else onReject?.(file);
      }}
      className="flex flex-col rounded-[30px] border-2 border-edge text-ink data-drop-target:border-dashed data-drop-target:border-ink data-drop-target:bg-s2"
    >
      <FileTrigger
        {...(accept && { acceptedFileTypes: accept })}
        onSelect={(files) => {
          const file = files?.[0];
          if (file) onSelect(file);
        }}
      >
        <Button className="flex cursor-pointer flex-col items-center gap-3 rounded-[28px] px-[20px] py-6 text-center hover:bg-s2">
          <ServiceDrop mark="" icon={Upload} size="lg" />
          <Text slot="label" className="type-body-strong">
            {label}
          </Text>
          <span className="type-label text-ink-2">{hint}</span>
        </Button>
      </FileTrigger>
    </DropZone>
  );
}

/** Props of {@link FileSummary}. */
export type FileSummaryProps = {
  name: string;
  /** Such as its size or what it holds. */
  detail: string;
} & (
  | { isInvalid?: false; invalidLabel?: never }
  | {
      /** The file was refused: say why next to it. */
      isInvalid: boolean;
      invalidLabel: string;
    }
);

/** A file that was chosen or is about to be written. */
export function FileSummary({ name, detail, isInvalid = false, invalidLabel }: FileSummaryProps) {
  return (
    <div
      className={`flex items-center gap-[14px] rounded-card bg-s2 px-[18px] py-4 text-ink ${isInvalid ? 'shadow-[inset_0_0_0_2px_var(--area-danger)]' : ''}`}
    >
      <Icon icon={isInvalid ? FileX : FileText} />
      <div className="min-w-0">
        <p className="type-body-strong [overflow-wrap:anywhere]">{name}</p>
        <p className="type-label text-ink-2">{detail}</p>
        {isInvalid && <p className="sr-only">{invalidLabel}</p>}
      </div>
    </div>
  );
}

/** Props of {@link FileButton}. */
export interface FileButtonProps {
  label: string;
  /** Extensions or MIME types that can be chosen. The server still checks the file. */
  accept?: string[];
  onSelect: (file: File) => void;
}

/** A button that opens the file chooser, such as to replace a refused file. */
export function FileButton({ label, accept, onSelect }: FileButtonProps) {
  return (
    <FileTrigger
      {...(accept && { acceptedFileTypes: accept })}
      onSelect={(files) => {
        const file = files?.[0];
        if (file) onSelect(file);
      }}
    >
      <ActionButton label={label} icon={Upload} />
    </FileTrigger>
  );
}
