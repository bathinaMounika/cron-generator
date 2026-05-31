from cron_generator import Config, generate

# Generate multiple cron expressions spread across the day.
crons = generate(
    Config(
        existing_crons=["0 0 * * *"],
        runs_per_day=4,
        max_runs_per_slot=1,
        slot_size_minutes=60,
    )
)
print("Generate:", crons)
