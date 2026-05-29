import pytest

from cron_generator import Config, generate


def test_generate_zero_runs():
    assert generate(
        Config(
            existing_crons=[],
            runs_per_day=0,
            max_runs_per_slot=1,
            slot_size_minutes=60,
        )
    ) == []


def test_generate_hourly_spread():
    crons = generate(
        Config(
            existing_crons=[],
            runs_per_day=4,
            max_runs_per_slot=1,
            slot_size_minutes=60,
        )
    )
    assert crons == ["0 0 * * *", "0 6 * * *", "0 12 * * *", "0 18 * * *"]


def test_generate_respects_existing_crons():
    crons = generate(
        Config(
            existing_crons=["0 0 * * *"],
            runs_per_day=2,
            max_runs_per_slot=1,
            slot_size_minutes=60,
        )
    )
    assert len(crons) == 2
    assert "0 0 * * *" not in crons


def test_generate_max_runs_per_slot():
    with pytest.raises(ValueError):
        generate(
            Config(
                existing_crons=[],
                runs_per_day=25,
                max_runs_per_slot=1,
                slot_size_minutes=60,
            )
        )


def test_generate_invalid_slot_size():
    with pytest.raises(ValueError):
        generate(
            Config(
                existing_crons=[],
                runs_per_day=1,
                max_runs_per_slot=1,
                slot_size_minutes=7,
            )
        )
