// Temporary Test-only validation; the released companion addon has no script.
import {world, system, BlockPermutation} from '@minecraft/server';
const variants=['alterstone','cobbled_alterstone','mossy_alterstone','veiny_alterstone','polished_alterstone','chiseled_alterstone','alterstone_bricks','polished_veiny_alterstone','chiseled_veiny_alterstone','veiny_alterstone_bricks'];
const prefix='ALTERSTONE_STAIRS_PROBE';
let dim, attempts=0, resolved=0;
const original=[], connections=[];
function set(p,permutation){
 const b=dim.getBlock(p);if(!b)throw Error('Unloaded test block');
 original.push({p,permutation:b.permutation});b.setPermutation(permutation);
}
function cleanup(){for(const v of original.reverse())dim.getBlock(v.p)?.setPermutation(v.permutation);}
function done(result){
 try{cleanup();world.tickingAreaManager.removeTickingArea('alterstone_stair_probe');}
 catch(e){result.cleanupError=String(e);result.pass=false;}
 console.warn(prefix+' '+JSON.stringify(result));
}
function* checkStates(){
 try{
  for(const v of variants)for(const facing of ['north','east','south','west'])for(const half of ['bottom','top'])for(const corner of ['none','inner_left','inner_right','outer_left','outer_right']){
   const p=BlockPermutation.resolve('quinn_alterstone:'+v+'_stairs',{'minecraft:cardinal_direction':facing,'minecraft:vertical_half':half,'minecraft:corner':corner});
   if(p.getState('minecraft:vertical_half')!==half || p.getState('minecraft:cardinal_direction')!==facing || p.getState('minecraft:corner')!==corner)throw Error('State resolution mismatch');
   resolved++;if(resolved%10===0)yield;
  }
  // Distinct positions keep adjacent cases independent. These are native block updates,
  // not simulated player clicks; console placement/render verification remains required.
  for(const half of ['bottom','top'])for(const side of [-1,1]){
   const n=connections.length;const center={x:25000+n*3,y:220,z:25000};
   const neighbor={x:center.x,y:center.y,z:center.z+side};
   set(center,BlockPermutation.resolve('quinn_alterstone:alterstone_stairs',{'minecraft:cardinal_direction':'north','minecraft:vertical_half':half}));
   set(neighbor,BlockPermutation.resolve('quinn_alterstone:cobbled_alterstone_stairs',{'minecraft:cardinal_direction':'east','minecraft:vertical_half':half}));
   connections.push({center,half,side});
  }
  system.runTimeout(()=>{
   try{
    const observed=connections.map(v=>({...v,corner:dim.getBlock(v.center).permutation.getState('minecraft:corner')}));
    const bottom=observed.some(v=>v.half==='bottom'&&v.corner!=='none');
    const top=observed.some(v=>v.half==='top'&&v.corner!=='none');
    done({pass:resolved===400&&bottom&&top,resolvedStates:resolved,automaticCornersBottom:bottom,automaticCornersTop:top,connections:observed});
   }catch(e){done({pass:false,error:String(e),resolvedStates:resolved});}
  },10);
 }catch(e){done({pass:false,error:String(e),resolvedStates:resolved});}
}
function begin(){
 try{
  if(!dim.isChunkLoaded({x:25010,y:220,z:25000})){
   if(++attempts<30){system.runTimeout(begin,20);return;}
   throw Error('Probe chunks failed to load');
  }
  system.runJob(checkStates());
 }catch(e){done({pass:false,error:String(e),resolvedStates:resolved});}
}
world.afterEvents.worldLoad.subscribe(()=>system.runTimeout(()=>{
 try{
  dim=world.getDimension('minecraft:overworld');
  world.tickingAreaManager.createTickingArea('alterstone_stair_probe',{dimension:dim,from:{x:24992,y:0,z:24992},to:{x:25023,y:255,z:25007}});
  system.runTimeout(begin,60);
 }catch(e){done({pass:false,error:String(e)});}
},20));
