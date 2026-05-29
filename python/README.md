# cron-generator (Python)

Generate cron expressions distributed across daily time slots.

## Install

```bash
pip install cron-generator
```

## Usage

```python
from cron_generator import Config, generate

crons = generate(
    Config(
        existing_crons=[],
        runs_per_day=4,
        max_runs_per_slot=1,
        slot_size_minutes=60,
    )
)
print(crons)
# ['0 0 * * *', '0 6 * * *', '0 12 * * *', '0 18 * * *']
```

## Development

```bash
pip install -e ".[dev]"
pytest
```

## Publish

```bash
python -m build
twine upload dist/*
```
