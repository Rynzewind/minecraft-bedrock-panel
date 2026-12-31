"""Build a native, script-free companion from the user's installed Myths & Magic assets."""
import argparse, copy, hashlib, json, re, shutil, zipfile
from pathlib import Path

BP_UUID='61b7c7d8-af56-49ea-86dc-250764c2a45c'
RP_UUID='c779ca71-1733-43c2-b52d-e289aa50edc3'
MM_BP='d40f5cf2-861b-4815-847d-296ca7db92ec'
NS='quinn_alterstone'
GEOMETRY='geometry.quinn_alterstone.stair'
VERSION=[1,0,1]
VARIANTS={
 'alterstone':'Alterstone', 'cobbled_alterstone':'Cobbled Alterstone',
 'mossy_alterstone':'Mossy Alterstone', 'veiny_alterstone':'Veiny Alterstone',
 'polished_alterstone':'Polished Alterstone', 'chiseled_alterstone':'Chiseled Alterstone',
 'alterstone_bricks':'Alterstone Brick', 'polished_veiny_alterstone':'Polished Veiny Alterstone',
 'chiseled_veiny_alterstone':'Chiseled Veiny Alterstone', 'veiny_alterstone_bricks':'Veiny Alterstone Brick'}
def load(p):return json.loads(re.sub(r'//[^\n]*','',p.read_text(encoding='utf-8-sig')))
def write(p,obj):
 p.parent.mkdir(parents=True,exist_ok=True);p.write_text(json.dumps(obj,indent=2)+'\n',encoding='utf-8')
def visibility(half,corner):
 full='bottom' if half=='bottom' else 'top'; step='top' if half=='bottom' else 'bottom'
 parts={'se','sw'}
 if corner=='inner_right':parts|={'nw' if half=='bottom' else 'ne'}
 if corner=='inner_left':parts|={'ne' if half=='bottom' else 'nw'}
 if corner=='outer_right':parts={'sw'}
 if corner=='outer_left':parts={'se'}
 return {f'{h}_{q}':h==full or q in parts for h in ('bottom','top') for q in ('se','sw','ne','nw')}

def build(bp,rp,out):
 out.mkdir(parents=True,exist_ok=True)
 source_blocks=load(rp/'blocks.json');source_atlas=load(rp/'textures/terrain_texture.json')['texture_data']
 mm_manifest=load(bp/'manifest.json')
 def manifest(name,uuid,moduleid,type):
  return {'format_version':2,'header':{'name':name,'description':'All ten Alterstone stair variants; native rotation, corners and upside-down placement.','uuid':uuid,'version':VERSION,'min_engine_version':[1,26,70]},'modules':[{'type':type,'uuid':moduleid,'version':VERSION}],'metadata':{'authors':['Quinn companion addon; original Alterstone textures by Alylica'],'product_type':'addon'}}
 bm=manifest('Alterstone Stairs (Behavior)',BP_UUID,'1b1bd7e3-62d4-42f5-baa0-4f556dc04d47','data')
 bm['dependencies']=[{'uuid':RP_UUID,'version':VERSION},{'uuid':MM_BP,'version':mm_manifest['header']['version']}]
 rm=manifest('Alterstone Stairs (Resources)',RP_UUID,'fc8e6709-6342-47b1-bd54-96a56dba9a447','resources');rm['capabilities']=['pbr']
 write(out/'BP/manifest.json',bm);write(out/'RP/manifest.json',rm)
 bones=[]
 for h,y in [('bottom',0),('top',8)]:
  for q,(x,z) in {'se':(-8,0),'sw':(0,0),'ne':(-8,-8),'nw':(0,-8)}.items():
   uv={}
   for face in ['north','south','east','west','up','down']:
    uv[face]={'uv':[x+8,z+8] if face in ('up','down') else [x+8 if face in ('north','south') else z+8,8-y], 'uv_size':[8,8], 'material_instance':face if face in ('up','down') else 'side'}
   bones.append({'name':h+'_'+q,'pivot':[0,0,0],'cubes':[{'origin':[x,y,z],'size':[8,8,8],'uv':uv}]})
 write(out/'RP/models/blocks/stairs.geo.json',{'format_version':'1.21.0','minecraft:geometry':[{'description':{'identifier':GEOMETRY,'texture_width':16,'texture_height':16,'visible_bounds_width':2,'visible_bounds_height':2,'visible_bounds_offset':[0,0.5,0]},'bones':bones}]})
 cubes={b['name']:b['cubes'][0] for b in bones}
 atlas={}; provenance={};rp_blocks={'format_version':[1,1,0]};lang=['pack.name=Alterstone Stairs','pack.description=Matching stairs for every solid Alterstone variant.']
 def texture(key):
  token='qalter_'+key
  if token in atlas:return token
  rel=source_atlas[key]['textures']
  if not isinstance(rel,str):raise ValueError('Unexpected animated/list texture '+key)
  src=rp/rel;target=out/'RP/textures/blocks/quinn_alterstone'/src.name
  target.parent.mkdir(parents=True,exist_ok=True)
  todo=[src.with_suffix(ext) for ext in ('.png','.tga','.texture_set.json') if src.with_suffix(ext).exists()]
  ts=src.with_suffix('.texture_set.json')
  if ts.exists():
   for channel in load(ts)['minecraft:texture_set'].values():
    if isinstance(channel,str):
     for ext in ('.png','.tga'):
      f=src.parent/(channel+ext)
      if f.exists():todo.append(f)
  for f in set(todo):
   dst=target.parent/f.name;shutil.copyfile(f,dst)
   provenance[str(f.relative_to(rp)).replace('\\','/')]=hashlib.sha256(f.read_bytes()).hexdigest()
  atlas[token]={'textures':str(target.relative_to(out/'RP')).replace('\\','/')}
  return token
 for variant,label in VARIANTS.items():
  ident=NS+':'+variant+'_stairs';short=variant+'_stairs'
  source=source_blocks['mm:'+variant]['textures']
  if isinstance(source,str):source={'side':source,'up':source,'down':source}
  materials={face:{'texture':texture(source.get(face,source.get('side'))),'render_method':'opaque'} for face in ['side','up','down']}
  materials['*']=copy.deepcopy(materials['side'])
  default_vis=visibility('bottom','none')
  geom=lambda v:{'identifier':GEOMETRY,'bone_visibility':v,'uv_lock':True}
  components={'minecraft:material_instances':materials,'minecraft:geometry':geom(default_vis),
    'minecraft:item_visual':{'geometry':{'identifier':GEOMETRY,'bone_visibility':default_vis},'material_instances':materials},
    'minecraft:support':{'shape':'stair'},'minecraft:selection_box':True,
    'minecraft:collision_box':[{'origin':cubes[n]['origin'],'size':cubes[n]['size']} for n,v in default_vis.items() if v],
    'minecraft:tags':['minecraft:cornerable_stairs','minecraft:is_pickaxe_item_destructible','pickaxe_mine'],
    'minecraft:destructible_by_mining':{'seconds_to_destroy':5,'item_specific_speeds':[{'item':{'tags':"q.any_tag('minecraft:is_pickaxe')"},'destroy_speed':1.5}]},
    'minecraft:destructible_by_explosion':{'explosion_resistance':6},'minecraft:map_color':'#675773',
    'minecraft:loot':'loot_tables/blocks/'+short+'.json','minecraft:connection_rule':{'accepts_connections_from':'all'}}
  permutations=[]
  for facing,rotation in {'north':180,'east':90,'south':0,'west':270}.items():
   for half in ('bottom','top'):
    for corner in ('none','inner_left','inner_right','outer_left','outer_right'):
     vis=visibility(half,corner)
     boxes=[{'origin':cubes[n]['origin'],'size':cubes[n]['size']} for n,v in vis.items() if v]
     condition=f"q.block_state('minecraft:cardinal_direction') == '{facing}' && q.block_state('minecraft:vertical_half') == '{half}' && q.block_state('minecraft:corner') == '{corner}'"
     permutations.append({'condition':condition,'components':{'minecraft:geometry':geom(vis),'minecraft:collision_box':boxes,'minecraft:selection_box':True,'minecraft:transformation':{'rotation':[0,rotation,0]},'minecraft:connection_rule':{'accepts_connections_from':'all','enabled_directions':[facing]},'minecraft:liquid_detection':{'detection_rules':[{'liquid_type':'water','can_contain_liquid':True,'on_liquid_touches':'blocking','stops_liquid_flowing_from_direction':['down' if half=='bottom' else 'up']}]}}})
  block={'format_version':'1.26.20','minecraft:block':{'description':{'identifier':ident,'menu_category':{'category':'construction','group':'minecraft:itemGroup.name.stairs'},'traits':{'minecraft:placement_position':{'enabled_states':['minecraft:vertical_half']},'minecraft:placement_direction':{'enabled_states':['minecraft:corner_and_cardinal_direction'],'blocks_to_corner_with':[{'tags':"q.any_tag('minecraft:cornerable_stairs')"}]}}},'components':components,'permutations':permutations}}
  write(out/'BP/blocks'/f'{short}.json',block)
  write(out/'BP/recipes'/f'{short}_craft.json',{'format_version':'1.20.10','minecraft:recipe_shaped':{'description':{'identifier':NS+':'+short+'_craft'},'tags':['crafting_table'],'unlock':[{'item':'mm:'+variant}],'pattern':['#  ','## ','###'],'key':{'#':{'item':'mm:'+variant}},'result':{'item':ident,'count':4}}})
  write(out/'BP/recipes'/f'{short}_stonecutter.json',{'format_version':'1.20.10','minecraft:recipe_shapeless':{'description':{'identifier':NS+':'+short+'_stonecutter'},'tags':['stonecutter'],'unlock':[{'item':'mm:'+variant}],'ingredients':[{'item':'mm:'+variant}],'result':{'item':ident,'count':1}}})
  write(out/'BP/loot_tables/blocks'/f'{short}.json',{'pools':[{'rolls':1,'entries':[{'type':'item','name':ident,'weight':1}]}]})
  rp_blocks[ident]={'sound':'stone'};lang.append('tile.'+ident+'.name='+label+' Stairs')
 write(out/'RP/blocks.json',rp_blocks)
 write(out/'RP/textures/terrain_texture.json',{'resource_pack_name':'Alterstone Stairs','texture_name':'atlas.terrain','texture_data':atlas})
 for language in ['en_US','en_GB']:
  p=out/'RP/texts'/f'{language}.lang';p.parent.mkdir(parents=True,exist_ok=True);p.write_text('\n'.join(lang)+'\n',encoding='utf-8')
 write(out/'RP/texts/languages.json',['en_US','en_GB'])
 write(out/'Build-Verification.json',{'version':VERSION,'bp_uuid':BP_UUID,'rp_uuid':RP_UUID,'variants':list(VARIANTS),'original_texture_sha256':provenance,'native_script_free':True})
 archive=out/('Alterstone-Stairs-'+'.'.join(map(str,VERSION))+'.mcaddon')
 with zipfile.ZipFile(archive,'w',zipfile.ZIP_DEFLATED,compresslevel=6) as z:
  for part in ['BP','RP']:
   for p in (out/part).rglob('*'):
    if p.is_file():z.write(p,str(p.relative_to(out)).replace('\\','/'))
 with zipfile.ZipFile(archive) as z:assert z.testzip() is None
 print(json.dumps({'archive':str(archive),'sha256':hashlib.sha256(archive.read_bytes()).hexdigest(),'variants':len(VARIANTS),'states':400}))

if __name__=='__main__':
 ap=argparse.ArgumentParser();ap.add_argument('source_bp',type=Path);ap.add_argument('source_rp',type=Path);ap.add_argument('output',type=Path)
 a=ap.parse_args();build(a.source_bp,a.source_rp,a.output)
