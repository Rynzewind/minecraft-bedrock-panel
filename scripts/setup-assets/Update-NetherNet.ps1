[CmdletBinding()]
param([string]$ServerRoot='C:\MinecraftServers',[string]$PackageRoot=(Split-Path $PSScriptRoot -Parent),[string]$ResultPath,[string[]]$ResumeServerIDs=@(),[switch]$ResumeInterrupted)
$ErrorActionPreference='Stop'
trap { if($ResultPath){[IO.File]::WriteAllText($ResultPath,(@{success=$false;message=$_.Exception.Message}|ConvertTo-Json))}; exit 1 }
. (Join-Path $PSScriptRoot 'Runtime-Operations.ps1')
$ServerRoot=[IO.Path]::GetFullPath($ServerRoot).TrimEnd('\')
$PackageRoot=[IO.Path]::GetFullPath($PackageRoot)
$multi=Join-Path $ServerRoot 'MultiServer'
$manifest=Get-Content -LiteralPath (Join-Path $PackageRoot 'release-hashes.json') -Raw|ConvertFrom-Json
foreach($name in @('update-panel.ps1','NetherNetOnline.exe')){
 $expected=$manifest.PSObject.Properties[$name].Value
 if(-not $expected -or (Get-FileHash -LiteralPath (Join-Path $PackageRoot $name)).Hash -ne $expected){throw "Release checksum failed: $name"}
}
$probe=(& (Join-Path $PackageRoot 'NetherNetOnline.exe') --probe)|ConvertFrom-Json
if($LASTEXITCODE -ne 0 -or -not $probe.authenticated_admission -or -not $probe.brokered_tokens -or $probe.protocol -le 0){throw 'The connection component did not pass its capability check.'}
$cfg=Get-Content -LiteralPath (Join-Path $multi 'config.json') -Raw|ConvertFrom-Json
$transition=@($cfg.servers|Where-Object {$_.protocol -ne $probe.protocol}).Count -gt 0
$statuses=@(Invoke-NNAdmin 'servers.list')
$running=@($statuses|Where-Object State -eq 'running'|ForEach-Object ID)
if($ResumeServerIDs.Count){
 if(@($ResumeServerIDs|Where-Object {$_ -notin @($cfg.servers|ForEach-Object id)}).Count){throw 'Unknown server requested for resume.'}
 $running=@($ResumeServerIDs|Select-Object -Unique)
}
if(@($statuses|Where-Object {$_.Players -gt 0 -or $_.State -notin @('running','stopped','failed')}).Count){throw 'Wait until everyone has left and the servers are ready or stopped.'}
if($transition){
 $check=Invoke-NNAdmin 'updates.check'
 $target=($check.release.version -split '\.')[0..2] -join '.'
 if($target -ne $probe.game_version){throw 'This installer does not support the currently available Minecraft release. Get a newer NetherNet installer before changing anything.'}
}
# Check every payload and installation state before stopping any process.
& (Join-Path $PackageRoot 'update-panel.ps1') -ServerRoot $ServerRoot -PackageRoot $PackageRoot -CheckOnly
$marker=Join-Path $ServerRoot 'network-maintenance'
if(Test-Path -LiteralPath $marker){
 $journal=Get-Content -LiteralPath (Join-Path $multi 'server-update.json') -Raw|ConvertFrom-Json
 if(-not $ResumeInterrupted -or $journal.phase -ne 'interrupted' -or $journal.recovery -or @($statuses|Where-Object State -ne 'stopped').Count -or (Get-Content -LiteralPath $marker -Raw) -notlike 'NetherNet update in progress.*'){
  throw 'Another maintenance operation is pending. Review it before updating.'
 }
}
[IO.File]::WriteAllText($marker,'NetherNet update in progress. Do not automatically start the servers until complete.')
try{
 & (Join-Path $PackageRoot 'update-panel.ps1') -ServerRoot $ServerRoot -PackageRoot $PackageRoot -LeaveServersStopped
 if($transition){
  $check=Invoke-NNAdmin 'updates.check'
  if(-not $check.release.compatible){throw $check.release.reason}
  if($check.needed){
   Invoke-NNAdmin 'updates.start' @{version=$check.release.version}|Out-Null
   $deadline=(Get-Date).AddMinutes(45)
   do{
    Start-Sleep -Seconds 1
    $status=Invoke-NNAdmin 'updates.status'
    if($status.done){break}
    if((Get-Date) -gt $deadline){throw 'Server update timed out. Leave the servers stopped and review the update journal.'}
   }while($true)
   if($status.recovery -or $status.phase -ne 'complete'){throw ('Minecraft update needs attention: '+$status.message)}
  }
  # The helper must reload the new server protocol before opening any listener.
  Invoke-NNAdmin 'system.shutdown'|Out-Null
  $deadline=(Get-Date).AddSeconds(30)
  do{
   $left=@(Get-CimInstance Win32_Process -Filter "Name='NetherNetMultiServer.exe'"|Where-Object ExecutablePath -eq (Join-Path $multi 'NetherNetMultiServer.exe'))
   if(-not $left.Count){break}
   if((Get-Date) -gt $deadline){throw 'Helper did not stop after the server update.'}
   Start-Sleep -Milliseconds 250
  }while($true)
  $updatedConfig=Get-Content -LiteralPath (Join-Path $multi 'config.json') -Raw|ConvertFrom-Json
  if(@($updatedConfig.servers|Where-Object {$_.protocol -ne $probe.protocol}).Count){throw 'Server protocol metadata did not update. Leave the servers stopped.'}
  # Record world opening conservatively before the first new-version startup.
  # The helper is stopped, so its in-memory journal cannot overwrite this record.
  if($running.Count){
   $journalPath=Join-Path $multi 'server-update.json'
   $journal=Get-Content -LiteralPath $journalPath -Raw|ConvertFrom-Json
   $journal.opened=$true
   $journal|Add-Member -NotePropertyName running -NotePropertyValue @($running) -Force
   $temporary=$journalPath+'.resume-'+[guid]::NewGuid().ToString('N')
   [IO.File]::WriteAllText($temporary,($journal|ConvertTo-Json -Depth 20),[Text.UTF8Encoding]::new($false))
   [IO.File]::Replace($temporary,$journalPath,$journalPath+'.before-resume')
  }
  Start-Process -FilePath (Join-Path $multi 'NetherNetMultiServer.exe') -ArgumentList ('"'+(Join-Path $multi 'config.json')+'"') -WorkingDirectory $multi -WindowStyle Hidden
  $ready=$false
  for($i=0;$i -lt 40;$i++){try{$null=Invoke-NNAdmin 'servers.list';$ready=$true;break}catch{Start-Sleep -Seconds 1}}
  if(-not $ready){throw 'Updated helper did not become ready.'}
 }
 foreach($id in $running){Invoke-NNAdmin 'server.start' @{server_id=$id}|Out-Null}
 $expectedConfig=Get-Content -LiteralPath (Join-Path $multi 'config.json') -Raw|ConvertFrom-Json
 $deadline=(Get-Date).AddSeconds(120)
 do{
  $ready=$true
  $statuses=@(Invoke-NNAdmin 'servers.list')
  foreach($id in $running){
   $current=@($statuses|Where-Object ID -eq $id)
   if($current.Count -ne 1){throw ('Missing server after update: '+$id)}
   if($current[0].State -eq 'failed'){throw ($id+' failed startup: '+$current[0].LastError)}
   if(-not $current[0].Ready){$ready=$false;continue}
   $expected=@($expectedConfig.servers|Where-Object id -eq $id)[0]
   $log=Invoke-NNAdmin 'server.logs' @{server_id=$id}
   $version=[regex]::Match($log,'Version:\s*(1\.\d+\.\d+\.\d+)').Groups[1].Value
   if($version -ne $expected.version){$ready=$false}
  }
  if($ready){break}
  if((Get-Date) -gt $deadline){throw 'The updated worlds did not pass readiness/version checks. Review their logs; startup remains paused.'}
  Start-Sleep -Seconds 1
 }while($true)
 Remove-Item -LiteralPath $marker
 if($ResultPath){[IO.File]::WriteAllText($ResultPath,(@{success=$true;message='NetherNet and compatible Minecraft update completed. Backups retained.'}|ConvertTo-Json))}
 Write-Output 'NetherNet update complete. Previous running/stopped states restored; backups retained under MultiServer\backups.'
}catch{
 throw ('Update needs attention. Automatic startup is paused by network-maintenance. Backups and the update journal are retained. '+$_.Exception.Message)
}
