import { generate } from "@bathina_mounika/cron-generator";

// Generate multiple cron expressions spread across the day.
const crons = generate({
  existingCrons: ["0 0 * * *"],
  runsPerDay: 4,
  maxRunsPerSlot: 1,
  slotSizeMinutes: 60,
});

console.log("Generate:", crons);
