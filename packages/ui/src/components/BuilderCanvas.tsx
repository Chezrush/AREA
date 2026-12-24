import { Plus } from 'lucide-react';
import { Fragment, type ReactNode } from 'react';
import { Button } from 'react-aria-components';
import { Icon } from './Icon';
import { press } from './press';
import { StepConnector } from './StepConnector';

/** The branches of a chain: "then" is the main one, "otherwise" the one of a false condition. */
export type CanvasBranch = 'then' | 'otherwise';

/** One reaction of a branch. */
export interface CanvasStep {
  id: string;
  /** A BuilderStep or an EmptyStep. */
  node: ReactNode;
  /** State of the neck that leads to this step during a run. */
  run?: 'live' | 'done';
}

/** Props of {@link BuilderCanvas}. */
export interface BuilderCanvasProps {
  /** Names the chain, such as "Steps of the AREA". */
  label: string;
  /** The big words beside the chain. */
  words: { when: string; condition: string; reactions: string };
  /** A BuilderStep with `isTrigger`, or an EmptyStep while nothing is chosen. */
  trigger: ReactNode;
  /** The trigger is chosen: the neck under it takes its colour. */
  hasTrigger?: boolean;
  /** A BuilderStep, or an EmptyStep that offers to add one. Without it there is no "if" line. */
  condition?: ReactNode;
  /** The reactions, those of a true condition when there is one. */
  steps: readonly CanvasStep[];
  /** What is shown while there is no reaction yet, an EmptyStep. */
  placeholder?: ReactNode;
  /** Set it when the condition is real: the chain forks. */
  otherwise?: {
    /** Such as "If yes". */
    yesLabel: string;
    /** Such as "Otherwise". */
    label: string;
    steps: readonly CanvasStep[];
    /** What is shown when nothing happens, an EmptyStep without `onPress`. */
    placeholder: ReactNode;
  };
  /** Under the last step of a branch, such as "End". */
  endLabel: string;
  /** Names the "+" of a neck. */
  insertLabel: string;
  /** The button at the end of a branch. */
  addLabel: string;
  /** Without it the chain is read only: no "+" and no button to add. */
  onInsert?: (branch: CanvasBranch, index: number) => void;
  /** An AppBar above the canvas. */
  bar?: ReactNode;
  /** An InspectorPanel of the selected step, or a help card. */
  panel?: ReactNode;
}

/** The flare that pours the "otherwise" branch out of the tube of the condition. */
const FORK = 'M55 0C55 24 40 42 0 42H140C100 42 85 24 85 0Z';
/** The flare that joins the condition to that tube. */
const ELBOW = 'M0 0C36 0 44 37 76 37V67C44 67 36 104 0 104Z';

const tag =
  'relative rounded-full bg-ink px-4 pt-2 pb-[9px] font-poster text-[1.35rem] leading-none font-black text-ground [font-stretch:70%]';

type ChainProps = Pick<BuilderCanvasProps, 'endLabel' | 'insertLabel' | 'addLabel' | 'onInsert'> & {
  branch: CanvasBranch;
  steps: readonly CanvasStep[];
  placeholder: ReactNode;
};

function Chain({
  branch,
  steps,
  placeholder,
  endLabel,
  insertLabel,
  addLabel,
  onInsert,
}: ChainProps) {
  return (
    <div className="flex min-w-0 flex-col">
      {steps.length === 0 && placeholder}
      {steps.map((step, i) => (
        <Fragment key={step.id}>
          {i > 0 && (
            <StepConnector
              isLive={step.run === 'live'}
              isDone={step.run === 'done'}
              {...(onInsert && { onInsert: () => onInsert(branch, i), insertLabel })}
            />
          )}
          {step.node}
        </Fragment>
      ))}
      {onInsert && (steps.length > 0 || branch === 'otherwise') && (
        <>
          <StepConnector isShort />
          <Button
            onPress={() => onInsert(branch, steps.length)}
            className={`relative z-[2] inline-flex min-h-[46px] cursor-pointer items-center gap-[10px] self-center rounded-full bg-surface px-[20px] py-2 font-web text-[1rem] font-bold text-ink hover:bg-s2 ${press}`}
          >
            <Icon icon={Plus} size="sm" />
            {addLabel}
          </Button>
        </>
      )}
      <StepConnector endLabel={endLabel} />
    </div>
  );
}

function Word({ children, isMuted }: { children: string; isMuted: boolean }) {
  return (
    <p
      className={`pt-[28px] font-poster text-[3.75rem] leading-[0.84] font-black tracking-[-0.022em] [font-stretch:64%] min-[900px]:col-start-1 max-[899px]:py-2 ${isMuted ? 'text-ink-2' : ''}`}
    >
      {children}
    </p>
  );
}

/**
 * The surface of the builder: a trigger, at most one condition with its two branches, and the
 * reactions, joined by necks of one material.
 */
export function BuilderCanvas({
  label,
  words,
  trigger,
  hasTrigger = true,
  condition,
  steps,
  placeholder,
  otherwise,
  endLabel,
  insertLabel,
  addLabel,
  onInsert,
  bar,
  panel,
}: BuilderCanvasProps) {
  const chain = {
    endLabel,
    insertLabel,
    addLabel,
    ...(onInsert && { onInsert }),
  };
  const insert = onInsert && { onInsert: () => onInsert('then', 0), insertLabel };
  // The run of a first step is shown on what leads to its branch.
  const firstRun = { isLive: steps[0]?.run === 'live', isDone: steps[0]?.run === 'done' };
  const otherwiseRun = otherwise?.steps[0]?.run;
  return (
    <div
      className={[
        'relative min-h-full bg-ground pt-4 text-ink',
        'bg-[radial-gradient(var(--area-dot)_1.6px,transparent_1.8px)] bg-[length:22px_22px] bg-[position:11px_11px]',
        // The canvas lifts its surfaces above the dots, in the dark theme.
        'dark:[--area-s1:#4C172A] dark:[--area-s2:#64263A]',
      ].join(' ')}
    >
      {bar}
      <div
        className={`flex flex-wrap items-start gap-5 px-[clamp(16px,3vw,48px)] pt-[24px] pb-[72px] ${panel === undefined ? 'justify-center' : 'justify-between max-[899px]:pb-[64dvh]'}`}
      >
        <section
          aria-label={label}
          className="grid min-w-0 flex-[0_1_930px] content-start grid-cols-1 min-[900px]:grid-cols-[156px_minmax(0,436px)_48px_minmax(0,290px)]"
        >
          <Word isMuted={false}>{words.when}</Word>
          <div className="flex min-w-0 flex-col min-[900px]:col-start-2">
            {trigger}
            {(condition !== undefined || steps.length > 0 || placeholder !== undefined) && (
              <StepConnector
                isFromTrigger={hasTrigger}
                // Under a condition, a reaction is only inserted after it.
                {...(condition === undefined && firstRun)}
                {...(condition === undefined && hasTrigger && insert)}
              />
            )}
          </div>
          {condition !== undefined && (
            <>
              <Word isMuted={!otherwise}>{words.condition}</Word>
              <div className="relative flex min-w-0 flex-col min-[900px]:col-start-2">
                {condition}
                {otherwise ? (
                  <>
                    <span
                      aria-hidden="true"
                      className="pointer-events-none absolute top-[37px] bottom-[41px] left-full w-[208px] rounded-tr-[74px] border-t-[30px] border-r-[30px] border-surface max-[899px]:hidden"
                    />
                    <svg
                      aria-hidden="true"
                      viewBox="0 0 76 104"
                      preserveAspectRatio="none"
                      className="pointer-events-none absolute top-0 left-[calc(100%-37px)] h-[104px] w-[76px] fill-s1 max-[899px]:hidden"
                    >
                      <path d={ELBOW} />
                    </svg>
                    <StepConnector branch={otherwise.yesLabel} {...firstRun} {...insert} />
                  </>
                ) : (
                  <StepConnector {...firstRun} {...insert} />
                )}
              </div>
            </>
          )}
          <Word isMuted={steps.length === 0}>{words.reactions}</Word>
          <div className="min-w-0 min-[900px]:col-start-2">
            <Chain branch="then" steps={steps} placeholder={placeholder} {...chain} />
          </div>
          {otherwise && (
            <section
              aria-label={otherwise.label}
              className="flex min-w-0 flex-col min-[900px]:col-start-4"
            >
              <div className="relative z-[2] flex h-[42px] justify-center min-[900px]:-mt-[42px]">
                <svg
                  aria-hidden="true"
                  viewBox="0 0 140 42"
                  preserveAspectRatio="none"
                  className={`absolute -top-px h-[44px] w-[140px] ${otherwiseRun ? 'fill-pistache' : 'fill-s1'}`}
                >
                  <path d={FORK} />
                </svg>
                <span aria-hidden="true" className={`${tag} self-center`}>
                  {otherwise.label}
                </span>
              </div>
              <Chain
                branch="otherwise"
                steps={otherwise.steps}
                placeholder={otherwise.placeholder}
                {...chain}
              />
            </section>
          )}
        </section>
        {panel}
      </div>
    </div>
  );
}
