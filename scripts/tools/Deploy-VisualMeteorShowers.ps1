param(
 [Parameter(Mandatory)][string]$AdminScript,
 [Parameter(Mandatory)][string]$PatchDirectory,
 [Parameter(Mandatory)][string]$OutputDirectory,
 [string[]]$ServerIDs=@('survival','creative'),
 [ValidateRange(1,24)][int]$WaitHours=24
)
$ErrorActionPreference='Stop'
$uuid='d40f5cf2-861b-4815-847d-296ca7db92ec'
$manifest=Get-Content -LiteralPath (Join-Path $PatchDirectory 'Patch-Verification.json') -Raw|ConvertFrom-Json
if(@($ServerIDs|Where-Object {$_ -notin @('survival','creative')}).Count){throw 'Only Survival/Creative deployment allowed'}
$results=@{};foreach($id in $ServerIDs){$results[$id]=@{Status='Waiting for empty Ready world'}}
New-Item -ItemType Directory -Path $OutputDirectory -Force|Out-Null
function SaveResult {
 @{UpdatedUTC=[DateTime]::UtcNow.ToString('o');Servers=$results;Scope='Natural shower meteors only; spells unchanged'}|
  ConvertTo-Json -Depth 8|Set-Content -LiteralPath (Join-Path $OutputDirectory 'Deployment.json') -Encoding utf8
}
SaveResult
$deadline=[DateTime]::UtcNow.AddHours($WaitHours)
while([DateTime]::UtcNow -lt $deadline){
 foreach($id in $ServerIDs){
  if($results[$id].Status -in @('Applied','Failed','Skipped')){continue}
  $closed=$false;$backup=$null;$pack=$null;$modified=@()
  try{
   $s=@(& $AdminScript -Method servers.list)|Where-Object ID -eq $id
   if(-not $s -or $s.Disabled -or $s.State -ne 'running' -or -not $s.Ready -or $s.Players -ne 0){continue}
   $root=if($id -eq 'survival'){'C:\MinecraftServers\Survival'}else{'C:\MinecraftServers\Creative'}
   $props=Get-Content -LiteralPath (Join-Path $root 'server.properties')
   $level=($props|Where-Object {$_ -match '^level-name='}|Select-Object -Last 1) -replace '^level-name=',''
   if([string]::IsNullOrWhiteSpace($level) -or $level -match '[\\/]'){throw 'Unexpected world directory'}
   $refs=Get-Content -LiteralPath (Join-Path $root "worlds\$level\world_behavior_packs.json") -Raw|ConvertFrom-Json
   if($refs.pack_id -notcontains $uuid){$results[$id]=@{Status='Skipped';Reason='Pack not active'};SaveResult;continue}
   $pack=Join-Path $root "behavior_packs\$uuid"
   $alreadyPatched=$true
   foreach($entry in $manifest.files.PSObject.Properties){
    if((Get-FileHash -LiteralPath (Join-Path $pack $entry.Name)).Hash.ToLower() -ne $entry.Value.patched_sha256){$alreadyPatched=$false}
   }
   if($alreadyPatched){$results[$id]=@{Status='Applied';AlreadyPatched=$true;VerifiedUTC=[DateTime]::UtcNow.ToString('o');Restarted=$false};SaveResult;continue}
   foreach($entry in $manifest.files.PSObject.Properties){
    if((Get-FileHash -LiteralPath (Join-Path $PatchDirectory $entry.Name)).Hash.ToLower() -ne $entry.Value.patched_sha256){throw 'Staged patch changed'}
    if((Get-FileHash -LiteralPath (Join-Path $pack $entry.Name)).Hash.ToLower() -ne $entry.Value.original_sha256){throw "Original changed; review $id before patching"}
   }
   # Atomic admission/empty-world gate rejects a new player racing this check.
   & $AdminScript -Method server.set_enabled -Parameters @{server_id=$id;enabled=$false}|Out-Null;$closed=$true
   $now=@(& $AdminScript -Method servers.list)|Where-Object ID -eq $id
   if($now.PID -ne 0 -or $now.State -ne 'stopped'){throw 'Server did not stop'}
   $backup=Join-Path 'C:\MinecraftServers\MultiServer\backups' ("visual-meteors-$id-"+(Get-Date -Format yyyyMMdd-HHmmss))
   foreach($entry in $manifest.files.PSObject.Properties){
    $file=Join-Path $pack $entry.Name
    if((Get-FileHash -LiteralPath $file).Hash.ToLower() -ne $entry.Value.original_sha256){throw 'Original changed while gating'}
    $dest=Join-Path $backup $entry.Name;New-Item -ItemType Directory -Path (Split-Path $dest) -Force|Out-Null
    Copy-Item -LiteralPath $file -Destination $dest
    $modified+=$entry.Name
    Copy-Item -LiteralPath (Join-Path $PatchDirectory $entry.Name) -Destination $file
    if((Get-FileHash -LiteralPath $file).Hash.ToLower() -ne $entry.Value.patched_sha256){throw 'Patched hash mismatch'}
   }
   $results[$id]=@{Status='Applied';AppliedUTC=[DateTime]::UtcNow.ToString('o');Backup=$backup;Restarted=$true}
  }catch{
   $reason=$_.Exception.Message
   # A player who joins before admission closes must not be kicked or treated as failure.
   if(-not $closed -and $reason -match 'players|player_active|maintenance'){$results[$id]=@{Status='Waiting for empty Ready world';LastGate=$reason}}
   else{
    if($closed -and $backup){foreach($rel in $modified){Copy-Item -LiteralPath (Join-Path $backup $rel) -Destination (Join-Path $pack $rel)}}
    $results[$id]=@{Status='Failed';Error=$reason;RestoredOriginalFiles=($modified.Count -gt 0)}
   }
  }finally{
   if($closed){try{& $AdminScript -Method server.set_enabled -Parameters @{server_id=$id;enabled=$true}|Out-Null}catch{$results[$id].Status='Failed';$results[$id].RestartError=$_.Exception.Message}}
   SaveResult
  }
 }
 if(@($ServerIDs|Where-Object {$results[$_].Status -notin @('Applied','Failed','Skipped')}).Count -eq 0){break}
 Start-Sleep -Seconds 15
}
foreach($id in $ServerIDs){if($results[$id].Status -notin @('Applied','Failed','Skipped')){$results[$id]=@{Status='Expired - not applied';Reason='Empty-world wait deadline reached'}}}
SaveResult
