# BuilderCanvas

The surface of the builder: trigger, at most one condition with two branches, reactions.

## Usage

```tsx
<BuilderCanvas label="Steps" words={…} trigger={<BuilderStep isTrigger … />} steps={reactions} onInsert={insert} … />
```

## Props

- `label`, `words` (`when`, `condition`, `reactions`).
- `trigger`, `hasTrigger`, `condition`, `steps` (`{ id, node, run? }`), `placeholder`.
- `otherwise`: `{ yesLabel, label, steps, placeholder }`, set when the condition is real.
- `endLabel`, `insertLabel`, `addLabel`, `onInsert(branch, index)`.
- `bar` (AppBar), `panel` (InspectorPanel).

## Notes

Every control is a button reachable in the order of the chain. Under 900 px the branches stack. Without a panel the chain is centred. Reordering is done with the tools of BuilderStep, not by dragging.

With a condition there is no "+" between the trigger and it: a first reaction is inserted under the condition. The `run` of the first step of a branch colours what leads to it.
