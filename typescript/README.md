# cron-generator (TypeScript)

Generate cron expressions distributed across daily time slots.

## Install

```bash
npm install @bathina_mounika/cron-generator
```

## Usage

```typescript
import { generate } from "@bathina_mounika/cron-generator";

const crons = generate({
  existingCrons: [],
  runsPerDay: 4,
  maxRunsPerSlot: 1,
  slotSizeMinutes: 60,
});
// ['0 0 * * *', '0 6 * * *', '0 12 * * *', '0 18 * * *']
```

## Development

```bash
npm install
npm test
npm run build
```

## Publish

```bash
npm publish --access public
```
