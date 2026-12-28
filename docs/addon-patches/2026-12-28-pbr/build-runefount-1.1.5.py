from pathlib import Path
import json,zipfile,io
bp=Path("Arcway_BP");rp=Path("Arcway_RP")
def save(p,obj):Path(p).write_text(json.dumps(obj,indent=2,ensure_ascii=False)+'\n',encoding='utf8')
out=Path("releases/Runefount-1.1.5.mcaddon")
with zipfile.ZipFile(out,'w') as archive:
 for root,name in [(bp,'Behavior'),(rp,'Resources')]:
  p=root/'manifest.json';m=json.loads(p.read_bytes())
  if root==rp:m['capabilities']=list(dict.fromkeys(m.get('capabilities',[])+['pbr']))
  for row in [m['header'],*m['modules'],*m.get('dependencies',[])]:
   if 'uuid' in row:row['version']=[1,1,5]
  save(p,m)
  buf=io.BytesIO()
  with zipfile.ZipFile(buf,'w',zipfile.ZIP_DEFLATED) as pack:
   for f in root.rglob('*'):
    if not f.is_file():continue
    if f.suffix in ['.js','.json']:f.read_bytes().decode('utf8')
    if f.suffix=='.json':json.loads(f.read_bytes())
    pack.write(f,f.relative_to(root).as_posix())
  assert zipfile.ZipFile(buf).testzip()==None
  archive.writestr('Runefount-'+name+'.mcpack',buf.getvalue())
print(out)
