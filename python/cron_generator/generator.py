from __future__ import annotations

from dataclasses import dataclass
from typing import List, Set

MINUTES_PER_DAY = 1440


@dataclass
class Config:
    existing_crons: List[str]
    runs_per_day: int
    max_runs_per_slot: int
    slot_size_minutes: int


def generate(config: Config) -> List[str]:
    if config.runs_per_day < 0:
        raise ValueError("runs_per_day must be >= 0")
    if config.runs_per_day == 0:
        return []
    if config.max_runs_per_slot <= 0:
        raise ValueError("max_runs_per_slot must be > 0")
    if config.slot_size_minutes <= 0:
        raise ValueError("slot_size_minutes must be > 0")
    if MINUTES_PER_DAY % config.slot_size_minutes != 0:
        raise ValueError(
            f"slot_size_minutes ({config.slot_size_minutes}) must evenly divide {MINUTES_PER_DAY}"
        )

    slots_per_day = MINUTES_PER_DAY // config.slot_size_minutes
    slot_runs = [0] * slots_per_day
    slot_minutes: List[Set[int]] = [set() for _ in range(slots_per_day)]

    for expr in config.existing_crons:
        trimmed = expr.strip()
        if not trimmed:
            continue
        try:
            times = _daily_run_minutes(trimmed)
        except ValueError as exc:
            raise ValueError(f"invalid existing cron {expr!r}: {exc}") from exc
        for minute in times:
            slot = minute // config.slot_size_minutes
            slot_runs[slot] += 1
            slot_minutes[slot].add(minute)

    selected_slots = _pick_slots(slot_runs, config.runs_per_day, config.max_runs_per_slot)
    crons: List[str] = []
    for slot in selected_slots:
        minute = _pick_minute_in_slot(slot, config.slot_size_minutes, slot_minutes[slot])
        hour = minute // 60
        min_of_hour = minute % 60
        crons.append(f"{min_of_hour} {hour} * * *")
        slot_runs[slot] += 1
        slot_minutes[slot].add(minute)

    crons.sort(key=_cron_minute_of_day)
    return crons


def _pick_slots(slot_runs: List[int], runs_per_day: int, max_runs_per_slot: int) -> List[int]:
    slots_per_day = len(slot_runs)
    occupancy = list(slot_runs)
    selected: List[int] = []

    while len(selected) < runs_per_day:
        preferred = (len(selected) * slots_per_day) // runs_per_day if runs_per_day else 0
        best_slot = -1
        best_occ = max_runs_per_slot + 1
        best_distance = slots_per_day + 1

        for offset in range(slots_per_day):
            slot = (preferred + offset) % slots_per_day
            if occupancy[slot] >= max_runs_per_slot:
                continue
            if occupancy[slot] < best_occ:
                best_occ = occupancy[slot]
                best_slot = slot
                best_distance = offset
                continue
            if occupancy[slot] == best_occ and offset < best_distance:
                best_slot = slot
                best_distance = offset

        if best_slot == -1:
            raise ValueError(
                f"cannot place {runs_per_day} runs: only {len(selected)} slot placements "
                "available under max_runs_per_slot"
            )

        selected.append(best_slot)
        occupancy[best_slot] += 1

    return selected


def _pick_minute_in_slot(slot: int, slot_size: int, occupied: Set[int]) -> int:
    start = slot * slot_size
    end = min(start + slot_size, MINUTES_PER_DAY)
    for minute in range(start, end):
        if minute not in occupied:
            return minute
    raise ValueError(f"no free minute in slot {slot}")


def _cron_minute_of_day(expr: str) -> int:
    fields = expr.split()
    if len(fields) < 2:
        return 0
    minute = int(fields[0])
    hour = int(fields[1])
    return hour * 60 + minute


def _daily_run_minutes(expr: str) -> List[int]:
    fields = expr.split()
    if len(fields) != 5:
        raise ValueError(f"expected 5 cron fields, got {len(fields)}")

    minutes = _expand_field(fields[0], 0, 59)
    hours = _expand_field(fields[1], 0, 23)

    for index, field in enumerate(fields[2:]):
        names = ("day-of-month", "month", "day-of-week")
        if field != "*":
            raise ValueError(f"{names[index]} field {field!r} is not supported (use *)")

    seen: Set[int] = set()
    runs: List[int] = []
    for hour in hours:
        for minute in minutes:
            mod = hour * 60 + minute
            if mod in seen:
                continue
            seen.add(mod)
            runs.append(mod)
    runs.sort()
    return runs


def _expand_field(field: str, min_val: int, max_val: int) -> List[int]:
    if field == "*":
        return list(range(min_val, max_val + 1))

    seen: Set[int] = set()
    values: List[int] = []

    for part in field.split(","):
        part = part.strip()
        if not part:
            raise ValueError("empty field segment")

        step = 1
        base = part
        if "/" in part:
            base, step_text = part.split("/", 1)
            step = int(step_text)
            if step <= 0:
                raise ValueError(f"invalid step value in {part!r}")

        segment: List[int]
        if base == "*":
            segment = list(range(min_val, max_val + 1, step))
        elif "-" in base:
            start_text, end_text = base.split("-", 1)
            start = int(start_text)
            end = int(end_text)
            if start < min_val or end > max_val or start > end:
                raise ValueError(f"range {base!r} out of bounds [{min_val},{max_val}]")
            segment = list(range(start, end + 1, step))
        else:
            value = int(base)
            if value < min_val or value > max_val:
                raise ValueError(f"value {value} out of bounds [{min_val},{max_val}]")
            segment = [value]

        for value in segment:
            if value not in seen:
                seen.add(value)
                values.append(value)

    if not values:
        raise ValueError(f"field {field!r} expanded to no values")

    values.sort()
    return values
