# TagField

> Traduction. La référence est la [page anglaise](../../../en/ui/components/TagField.md).

Plusieurs valeurs courtes saisies l’une après l’autre, comme des adresses e-mail.

## Utilisation

```tsx
<TagField label={t('emails')} type="email" values={emails} onChange={setEmails} removeLabel={(value) => t('remove', { value })} />
```

## Props

- `label, hint, error`.
- `values, onChange` : les valeurs, contrôlées.
- `removeLabel` : nomme le bouton qui retire une valeur.
- `placeholder, type ('text' | 'email'), isDisabled`.

## Notes

Entrée, une virgule, un point-virgule ou la sortie du champ ajoutent la saisie ; une valeur n’est jamais ajoutée deux fois. Retour arrière sur un champ vide retire la dernière. La validation des valeurs revient à l’appelant, par `error`.
