import { useId } from 'react';
import { Logo } from './Logo';

/** Props of {@link NotificationPreview}. */
export interface NotificationPreviewProps {
  /** The system whose look is imitated. */
  platform: 'ios' | 'android';
  /** Says what is shown, such as "iOS · lock screen, 361 pt". */
  caption: string;
  appName: string;
  /** When, such as "now". */
  time: string;
  title: string;
  body: string;
}

// The colours and fonts of the phones, not of the product: they do not follow the theme.
const ios = '[font-family:-apple-system,BlinkMacSystemFont,"SF_Pro_Text",Inter,sans-serif]';
const android = '[font-family:Roboto,Inter,sans-serif]';

/** A push notification as the phone will show it, before it is sent. */
export function NotificationPreview({
  platform,
  caption,
  appName,
  time,
  title,
  body,
}: NotificationPreviewProps) {
  const id = useId();
  return (
    <figure aria-labelledby={id} className="flex min-w-0 flex-col gap-2 text-ink">
      <figcaption id={id} className="type-caption font-bold text-ink-2">
        {caption}
      </figcaption>
      {platform === 'ios' ? (
        <div className="w-[393px] max-w-full rounded-[22px] bg-[#173845] p-4">
          <div
            className={`flex gap-3 rounded-[24px] bg-[rgb(40_36_44/0.92)] p-[14px] text-[#fff] shadow-float ${ios}`}
          >
            <span
              aria-hidden="true"
              className="flex size-[38px] shrink-0 overflow-hidden rounded-[9px] bg-mandarine text-cassis [&_path:first-child]:stroke-orgeat [&_svg]:size-full"
            >
              <Logo variant="mark" />
            </span>
            <div className="min-w-0 flex-1 text-[15px] leading-[1.3] [overflow-wrap:anywhere]">
              <p className="flex justify-between gap-2 text-[13px] font-semibold opacity-70">
                <span>{appName}</span>
                <span>{time}</span>
              </p>
              <p className="font-bold">{title}</p>
              <p>{body}</p>
            </div>
          </div>
        </div>
      ) : (
        <div className="w-[412px] max-w-full rounded-[22px] bg-[#121212] p-4">
          <div
            className={`rounded-[24px] bg-[#2b2930] p-4 text-[#e6e0e9] [overflow-wrap:anywhere] ${android}`}
          >
            <p className="flex items-center gap-2 text-[12px] leading-none text-[#cac4d0]">
              <span
                aria-hidden="true"
                className="flex size-[22px] items-center justify-center rounded-full bg-mandarine text-cassis [&_path:first-child]:stroke-cassis [&_svg]:size-[14px]"
              >
                <Logo variant="mark" />
              </span>
              {appName} · {time}
            </p>
            <p className="mt-[10px] text-[15px] leading-[1.3] font-medium">{title}</p>
            <p className="text-[14px] leading-[1.4] text-[#cac4d0]">{body}</p>
          </div>
        </div>
      )}
    </figure>
  );
}
