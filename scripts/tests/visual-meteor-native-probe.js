// Temporary Test-only native-engine probe. Never activate on production.
import {world, system, ItemStack} from '@minecraft/server';
const tag='VISUAL_METEOR_PROBE';
const area='visual_meteor_probe';
let dim, attempts=0, hurtEvents=0;
const saved=[], actors=[], meteors=[];
world.afterEvents.entityHurt.subscribe(e=>{
 if(actors.some(a=>a.isValid && a.id===e.hurtEntity.id))hurtEvents++;
});
function finish(result){
 try{
  for(const e of [...actors,...meteors])if(e.isValid)e.remove();
  for(const {p,permutation} of saved)dim.getBlock(p)?.setPermutation(permutation);
  world.tickingAreaManager.removeTickingArea(area);
 }catch(e){result.cleanupError=String(e);result.pass=false;}
 console.warn(tag+' '+JSON.stringify(result));
}
function rememberSet(x,y,z,type){
 const p={x,y,z};const b=dim.getBlock(p);
 saved.push({p,permutation:b.permutation});b.setType(type);
}
function run(){
 try{
  if(!dim.isChunkLoaded({x:25000,y:200,z:25000})){
   if(++attempts<30){system.runTimeout(run,20);return;}
   throw Error('Probe chunk failed to load');
  }
  for(let x=24996;x<=25007;x++)for(let z=24996;z<=25007;z++)rememberSet(x,198,z,'minecraft:stone');
  rememberSet(25003,199,25000,'minecraft:oak_log');
  rememberSet(25003,200,25000,'minecraft:oak_leaves');
  rememberSet(25006,199,25000,'minecraft:snow_layer');
  const cow=dim.spawnEntity('minecraft:cow',{x:25000.5,y:199,z:25000.5});actors.push(cow);
  const stand=dim.spawnEntity('minecraft:armor_stand',{x:24998.5,y:199,z:25000.5});actors.push(stand);
  const item=dim.spawnItem(new ItemStack('minecraft:diamond',1),{x:24997.5,y:199,z:25000.5});actors.push(item);
  const health=cow.getComponent('minecraft:health').currentValue;
  const before=[];
  for(let x=24996;x<=25007;x++)for(let y=198;y<=205;y++)for(let z=24999;z<=25001;z++){
   const p={x,y,z};before.push({p,type:dim.getBlock(p).typeId});
  }
  for(const x of [25000.5,25003.5,25006.5]){
   const m=dim.spawnEntity('mm:meteorite',{x,y:204,z:25000.5},{spawnEvent:'mm:world_meteor'});
   if(!m.getProperty('mm:world_meteor'))throw Error('Spawn event did not mark natural meteor');
   m.getComponent('minecraft:projectile').shoot({x:0,y:-0.5,z:0});meteors.push(m);
  }
  system.runTimeout(()=>{
   try{
    const unchanged=before.every(({p,type})=>dim.getBlock(p).typeId===type);
    const sameHealth=cow.isValid && cow.getComponent('minecraft:health').currentValue===health;
    const survivors=actors.every(e=>e.isValid);
    const removed=meteors.every(e=>!e.isValid);
    finish({pass:unchanged&&sameHealth&&survivors&&removed&&hurtEvents===0,blocksUnchanged:unchanged,cowHealthUnchanged:sameHealth,armorStandAndItemSurvive:survivors,allThreeMeteorsRemoved:removed,hurtEvents});
   }catch(e){finish({pass:false,error:String(e)});}
  },100);
 }catch(e){finish({pass:false,error:String(e)});}
}
world.afterEvents.worldLoad.subscribe(()=>system.runTimeout(()=>{
 try{
  dim=world.getDimension('minecraft:overworld');
  world.tickingAreaManager.createTickingArea(area,{dimension:dim,from:{x:24992,y:0,z:24992},to:{x:25007,y:255,z:25007}});
  system.runTimeout(run,60);
 }catch(e){finish({pass:false,error:String(e)});}
},20));
