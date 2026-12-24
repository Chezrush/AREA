# ApprovalCard

A serious action that a second person has to accept.

## Usage

```tsx
<ApprovalCard title={title} status={<StatusBadge kind="warn" icon={Hourglass} label={t('pending')} />}
  facts={facts} meta={who} actions={buttons} />
```

## Props

- `title, icon?`: the action.
- `status`: a StatusBadge (pending, approved, rejected, expired).
- `facts?`: what it will do.
- `summary?`: where the request stands, in one strong sentence, once it is decided.
- `meta`: who asked, when and why.
- `actions?`: buttons or a link.

## Notes

For one’s own request, wrap the approve button in `DisabledWithReason`.
