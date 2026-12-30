import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import assert from 'node:assert/strict';
import {test} from 'node:test';

const root=process.argv[2];
if(!root) throw Error('Pass behavior-pack root');
const file=path.join(root,'scripts/misc/meteorShower.js');
function fixture(){
 const subscriptions={}; const calls=[];
 const events=new Proxy({}, {get:(_,name)=>({subscribe:fn=>(subscriptions[name]??=[]).push(fn)})});
 const world={afterEvents:events};
 const system={runInterval(){},runTimeout(){throw Error('Unexpected delayed impact mutation')}};
 const dim=new Proxy({playSound:(...a)=>calls.push(['sound',...a]),spawnParticle:(...a)=>calls.push(['particle',...a])},{get:(o,k)=>{if(k in o)return o[k];throw Error(`Unsafe dimension access: ${String(k)}`)}});
 let source=fs.readFileSync(file,'utf8').replace(/import\s*\{[^}]*\}\s*from\s*["']@minecraft\/server["'];?/,'').replaceAll('export function','function');
 vm.runInNewContext(source,{world,system,console,Math});
 const projectile={isValid:true,typeId:'mm:meteorite',getProperty:()=>true,remove(){this.isValid=false;calls.push(['remove'])}};
 return {subscriptions,calls,dim,projectile};
}
for(const event of ['projectileHitBlock','projectileHitEntity']){
 test(`${event}: shower impact is particles/sounds/removal only`,()=>{
  const f=fixture();
  const e={projectile:f.projectile,dimension:f.dim,location:{x:0,y:64,z:0},getEntityHit(){throw Error('Do not dereference hit entities')}};
  for(const fn of f.subscriptions[event]??[])fn(e);
  assert.equal(f.calls.filter(c=>c[0]==='remove').length,1);
  assert.ok(f.calls.some(c=>c[0]==='particle'));
 });
 test(`${event}: spell meteors remain outside shower handler`,()=>{
  const f=fixture();f.projectile.getProperty=()=>false;
  for(const fn of f.subscriptions[event]??[])fn({projectile:f.projectile,getEntityHit(){throw Error('Spell handler must remain untouched')}});
  assert.equal(f.calls.length,0);
 });
}
test('light event cannot change terrain for shower meteors',()=>{
 const f=fixture();
 Object.defineProperty(f.projectile,'dimension',{get(){throw Error('Terrain access from light event')}});
 for(const fn of f.subscriptions.dataDrivenEntityTrigger??[])fn({eventId:'mm:create_light',entity:f.projectile});
 assert.equal(f.calls.length,0);
});
test('native shower group disables impact damage, breaking and ignition; base spell stays damaging',()=>{
 const e=JSON.parse(fs.readFileSync(path.join(root,'entities/utility/meteorite.json'),'utf8'))['minecraft:entity'];
 const g=e.component_groups['mm:world_meteor'];
 assert.equal(g['minecraft:break_blocks'],undefined);
 assert.equal(g['minecraft:timer'],undefined);
 const p=g['minecraft:projectile'];assert.ok(p,'Shower must override base projectile');
 assert.equal(p.on_hit.impact_damage,undefined,'Even zero-damage impact components can emit hurt events');
 assert.deepEqual(p.on_hit,{});
 assert.equal(p.on_hit.catch_fire,undefined);
 assert.equal(p.catch_fire,undefined);
 assert.equal(p.reflect_on_hurt,false);
 assert.equal(e.components['minecraft:projectile'].on_hit.impact_damage.damage,1);
 assert.ok(e.component_groups['mm:regular_meteor']);
});
