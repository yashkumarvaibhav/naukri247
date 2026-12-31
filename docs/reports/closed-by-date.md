# Application closing day

## Progress

Tests first on `task/closed-by-date` from `71b148ff`. Synthetic Actions fixtures only.

- `d58ed1ae17db53827007c5793d5feb1cf7b45b31` started crawler 52994389098 and API 52994389304.
  The API / core formatted-source artifact differed in OutageCatalog (line wrapping of the
  upgrade condition, query, export and fence). Applied that artifact before the final format
  step. ConfirmationProbe also explicitly expected expired ID 100012 in Browse. Updated
  its expected IDs for both confirmation modes. Added offline restart and warm group checks.
