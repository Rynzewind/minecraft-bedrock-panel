"""Stage a narrow Myths & Magic 1.0.9 patch; never writes to a live pack."""
import argparse
import copy
import hashlib
import json
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument('source', type=Path)
parser.add_argument('destination', type=Path)
args = parser.parse_args()
if args.source.resolve() == args.destination.resolve():
    raise SystemExit('Stage into a separate directory')

relative = ['scripts/misc/meteorShower.js', 'entities/utility/meteorite.json']
original = {name: (args.source / name).read_bytes() for name in relative}
text = original[relative[0]].decode('utf-8-sig')
marker = '//meteor behaviour'
if text.count(marker) != 1 or 'const damage = 45' not in text:
    raise SystemExit('Unexpected upstream meteor script; review before patching')
tail = '''//meteor behaviour — locally modified: natural showers are visual-only.
// Combat spell handlers remain in magicPassive.js and ignore world meteors.
function visualMeteorImpact(event) {
    const meteor = event.projectile;
    if (!meteor || !meteor.isValid || meteor.typeId !== "mm:meteorite") return;
    if (!meteor.getProperty("mm:world_meteor")) return;
    try {
        const dim = event.dimension;
        const loc = event.location;
        dim.playSound("weather.meteor.explode", loc, { pitch: 1, volume: 1 });
        dim.playSound("spell.terraform.platform_rise", loc, { pitch: 1 });
        dim.spawnParticle("mm:meteor_groundhit", loc);
        for (let i = 0; i < 3; i++) dim.spawnParticle("mm:meteor_explosion", loc);
        dim.spawnParticle("mm:meteor_hit_0", loc);
    } finally {
        if (meteor.isValid) meteor.remove();
    }
}
world.afterEvents.projectileHitBlock.subscribe(visualMeteorImpact);
world.afterEvents.projectileHitEntity.subscribe(visualMeteorImpact);
// No create_light handler: cosmetic showers must never write/delete blocks.
'''
patched_script = (text[:text.index(marker)] + tail).encode('utf-8')
entity_doc = json.loads(original[relative[1]])
entity = entity_doc['minecraft:entity']
base = copy.deepcopy(entity['components']['minecraft:projectile'])
if base['on_hit']['impact_damage']['damage'] != 1:
    raise SystemExit('Unexpected base spell projectile; review before patching')
projectile = copy.deepcopy(base)
projectile['on_hit'] = {}  # No impact_damage: even zero damage can emit entityHurt.
projectile['reflect_on_hurt'] = False
projectile['semi_random_diff_damage'] = False
group = entity['component_groups']['mm:world_meteor']
group.pop('minecraft:timer', None)
group.pop('minecraft:break_blocks', None)
group['minecraft:projectile'] = projectile
group['minecraft:pushable'] = {'is_pushable': False, 'is_pushable_by_piston': False}
assert entity['components']['minecraft:projectile'] == base
patched_entity = (json.dumps(entity_doc, indent=2) + '\n').encode('utf-8')
outputs = dict(zip(relative, [patched_script, patched_entity]))
record = {'scope': 'Natural meteor showers only; combat spell preserved', 'files': {}}
for name, data in outputs.items():
    dest = args.destination / name
    dest.parent.mkdir(parents=True, exist_ok=True)
    dest.write_bytes(data)
    record['files'][name] = {'original_sha256': hashlib.sha256(original[name]).hexdigest(),
                            'patched_sha256': hashlib.sha256(data).hexdigest()}
(args.destination / 'Patch-Verification.json').write_text(json.dumps(record, indent=2)+'\n', encoding='utf-8')
print(json.dumps(record, indent=2))
