import json
import sys
import unittest
import uuid
from pathlib import Path

ROOT = Path(sys.argv.pop(1))
EXPECTED = {'alterstone','cobbled_alterstone','mossy_alterstone','veiny_alterstone',
            'polished_alterstone','chiseled_alterstone','alterstone_bricks',
            'polished_veiny_alterstone','chiseled_veiny_alterstone','veiny_alterstone_bricks'}
def read(p): return json.loads(p.read_text(encoding='utf-8-sig'))

class StairsTests(unittest.TestCase):
 def test_all_manifest_uuids_are_canonical(self):
  seen=set()
  for part in ['BP','RP']:
   m=read(ROOT/part/'manifest.json')
   for value in [m['header']['uuid']]+[x['uuid'] for x in m['modules']]:
    self.assertEqual(str(uuid.UUID(value)),value)
    self.assertNotIn(value,seen);seen.add(value)
   for dep in m.get('dependencies',[]):
    if 'uuid' in dep:self.assertEqual(str(uuid.UUID(dep['uuid'])),dep['uuid'])
 def test_all_variants_and_recipes(self):
  blocks=list((ROOT/'BP/blocks').glob('*.json'))
  self.assertEqual({p.stem.removesuffix('_stairs') for p in blocks},EXPECTED)
  for p in blocks:
   b=read(p)['minecraft:block']; ident=b['description']['identifier']
   self.assertEqual(ident,'quinn_alterstone:'+p.stem)
   self.assertNotIn('minecraft:flammable',b['components'])
   craft=read(ROOT/'BP/recipes'/f'{p.stem}_craft.json')['minecraft:recipe_shaped']
   self.assertEqual(craft['result'],{'item':ident,'count':4})
   self.assertEqual(craft['key']['#']['item'],'mm:'+p.stem.removesuffix('_stairs'))
   self.assertEqual(craft['unlock'],[{'item':'mm:'+p.stem.removesuffix('_stairs')}])
   cut=read(ROOT/'BP/recipes'/f'{p.stem}_stonecutter.json')['minecraft:recipe_shapeless']
   self.assertEqual(cut['result'],{'item':ident,'count':1})
   self.assertIn('stonecutter',cut['tags'])
   self.assertEqual(cut['unlock'],craft['unlock'])
   self.assertEqual(read(ROOT/'BP/loot_tables/blocks'/f'{p.stem}.json')['pools'][0]['entries'][0]['name'],ident)
 def test_collision_matches_visible_geometry_for_all_400_states(self):
  geo=read(ROOT/'RP/models/blocks/stairs.geo.json')['minecraft:geometry'][0]
  cubes={b['name']:b['cubes'][0] for b in geo['bones']}
  self.assertEqual(len(cubes),8)
  for p in (ROOT/'BP/blocks').glob('*.json'):
   b=read(p)['minecraft:block'];self.assertEqual(len(b['permutations']),40)
   conditions=set()
   for perm in b['permutations']:
    self.assertNotIn(perm['condition'],conditions);conditions.add(perm['condition'])
    c=perm['components'];vis=c['minecraft:geometry']['bone_visibility']
    expected=sorted((tuple(cubes[n]['origin']),tuple(cubes[n]['size'])) for n,v in vis.items() if v)
    actual=sorted((tuple(x['origin']),tuple(x['size'])) for x in c['minecraft:collision_box'])
    self.assertEqual(actual,expected)
    self.assertTrue(c['minecraft:selection_box'])
    volume=sum(x['size'][0]*x['size'][1]*x['size'][2] for x in c['minecraft:collision_box'])
    wanted=3584 if 'inner_' in perm['condition'] else 2560 if 'outer_' in perm['condition'] else 3072
    self.assertEqual(volume,wanted)
    for box in c['minecraft:collision_box']:
     self.assertEqual(box['size'],[8,8,8])
    self.assertIn(c['minecraft:transformation']['rotation'][1],[0,90,180,270])
 def test_native_traits_and_no_script_loop(self):
  m=read(ROOT/'BP/manifest.json')
  self.assertTrue(all(x['type']!='script' for x in m['modules']))
  for p in (ROOT/'BP/blocks').glob('*.json'):
   traits=read(p)['minecraft:block']['description']['traits']
   self.assertIn('minecraft:vertical_half',traits['minecraft:placement_position']['enabled_states'])
   self.assertIn('minecraft:corner_and_cardinal_direction',traits['minecraft:placement_direction']['enabled_states'])
 def test_pbr_and_asset_references(self):
  rp=ROOT/'RP';self.assertIn('pbr',read(rp/'manifest.json')['capabilities'])
  self.assertEqual(read(rp/'manifest.json')['metadata']['product_type'],'addon')
  atlas=read(rp/'textures/terrain_texture.json')['texture_data']
  for v in atlas.values():
   base=rp/v['textures'];self.assertTrue(base.with_suffix('.png').exists() or base.with_suffix('.tga').exists())
   ts=base.with_suffix('.texture_set.json')
   if ts.exists():
    for channel in read(ts)['minecraft:texture_set'].values():
     if isinstance(channel,str):self.assertTrue((base.parent/(channel+'.png')).exists() or (base.parent/(channel+'.tga')).exists())
  for p in (ROOT/'BP/blocks').glob('*.json'):
   for material in read(p)['minecraft:block']['components']['minecraft:material_instances'].values():
    self.assertIn(material['texture'],atlas)

if __name__=='__main__': unittest.main()
