"""Named sample presets. Values are examples for the write-up."""

PRESETS = {
    'Cashout Radar': 'Preset Cashout Radar on the THE FINALS page.',
    'ESP': 'THE FINALS entry called ESP.',
    'Aimbot': 'Preset Aimbot on the THE FINALS page.',
}


def names():
    return list(PRESETS)


def get(name):
    return PRESETS[name]
# vnuh-a3cf
