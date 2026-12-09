param([string]$FixtureRoot,[string]$ProbeExe)
$ErrorActionPreference='Stop'
$assets=Join-Path $FixtureRoot 'package\setup-assets'
New-Item -ItemType Directory -Path $assets -Force|Out-Null
Copy-Item -LiteralPath (Join-Path $PSScriptRoot '../setup-assets/Update-NetherNet.ps1') -Destination $assets
Copy-Item -LiteralPath $ProbeExe -Destination (Join-Path $FixtureRoot 'package\NetherNetOnline.exe')
@'
function Invoke-NNAdmin([string]$Method,[hashtable]$Parameters=@{}) {
 $global:updateEvents.Add($Method)
 switch($Method){
  'servers.list' {if($global:testStartupFailed -and $global:testStarted){return @([pscustomobject]@{ID='creative';State='failed';Ready=$false;Players=0;LastError='fixture startup failure'})};return @([pscustomobject]@{ID='creative';State='running';Ready=$true;Players=$global:testPlayers},[pscustomobject]@{ID='survival';State='stopped';Players=0})}
  'updates.check' {return [pscustomobject]@{release=[pscustomobject]@{version=$global:testVersion;compatible=$true};needed=$true}}
  'updates.start' { '{"servers":[{"id":"creative","protocol":2259,"version":"1.26.70.3"}]}'|Set-Content (Join-Path $global:testRoot 'MultiServer\config.json') }
  'server.start' {$global:testStarted=$true}
  'server.logs' {return 'Version: 1.26.70.3'}
  'updates.status' {return [pscustomobject]@{done=$true;recovery=$false;phase=$global:testPhase;message='fixture'}}
 }
}
function global:Get-CimInstance {param($ClassName,$Filter);return @()}
function global:Start-Process {param($FilePath,$ArgumentList,$WorkingDirectory,$WindowStyle);$global:updateEvents.Add('helper.restart')}
function global:Start-Sleep {param($Seconds,$Milliseconds)}
'@ | Set-Content (Join-Path $assets 'Runtime-Operations.ps1')
@'
param($ServerRoot,$PackageRoot,[switch]$CheckOnly,[switch]$LeaveServersStopped)
if($CheckOnly){$global:updateEvents.Add('payload.check')}else{if(-not $LeaveServersStopped){throw 'Old protocol servers could restart too soon'};$global:updateEvents.Add('payload.install')}
'@ | Set-Content (Join-Path $FixtureRoot 'package\update-panel.ps1')
$hashes=@{}
foreach($f in @('NetherNetOnline.exe','update-panel.ps1')){$hashes[$f]=(Get-FileHash -LiteralPath (Join-Path $FixtureRoot ('package\'+$f))).Hash}
$hashes|ConvertTo-Json|Set-Content (Join-Path $FixtureRoot 'package\release-hashes.json')
foreach($scenario in @('success','players','future','failed','startupfailed')){
 $root=Join-Path $FixtureRoot $scenario
 New-Item -ItemType Directory -Path (Join-Path $root 'MultiServer') -Force|Out-Null
 '{"servers":[{"id":"creative","protocol":2225}]}'|Set-Content (Join-Path $root 'MultiServer\config.json')
 $global:testRoot=$root
 $global:updateEvents=[Collections.Generic.List[string]]::new()
 $global:testStarted=$false;$global:testStartupFailed=($scenario -eq 'startupfailed')
 $global:testPlayers=0;$global:testVersion='1.26.70.3';$global:testPhase='complete'
 if($scenario -eq 'players'){$global:testPlayers=1}
 if($scenario -eq 'future'){$global:testVersion='1.26.80.1'}
 if($scenario -eq 'failed'){$global:testPhase='failed'}
 '{"opened":false,"done":true,"phase":"complete","version":"1.26.70.3"}'|Set-Content (Join-Path $root 'MultiServer\server-update.json')
 $result=Join-Path $root 'result.json'
 & (Join-Path $assets 'Update-NetherNet.ps1') -ServerRoot $root -PackageRoot (Join-Path $FixtureRoot 'package') -ResultPath $result
 $r=Get-Content -LiteralPath $result -Raw|ConvertFrom-Json
 if($scenario -eq 'success'){
  if(-not $r.success){throw $r.message}
  $expected='servers.list,updates.check,payload.check,payload.install,updates.check,updates.start,updates.status,system.shutdown,helper.restart,servers.list,server.start,servers.list,server.logs'
  if(($global:updateEvents -join ',') -ne $expected){throw ('Wrong update order: '+($global:updateEvents -join ','))}
  if(Test-Path (Join-Path $root 'network-maintenance')){throw 'Successful update left maintenance paused'}
 }else{
  if($r.success){throw "Invalid success: $scenario"}
  if($scenario -in @('players','future') -and $global:updateEvents.Contains('payload.install')){throw 'Unsafe preflight replaced software'}
  if($scenario -eq 'failed'){
   if(-not(Test-Path (Join-Path $root 'network-maintenance'))){throw 'Failed update lost startup pause'}
   if($global:updateEvents.Contains('server.start')){throw 'Failed update started a server'}
  }
 }
 if($scenario -in @('success','startupfailed')){
  $journal=Get-Content (Join-Path $root 'MultiServer\server-update.json') -Raw|ConvertFrom-Json
  if(-not $journal.opened -or $journal.running -notcontains 'creative'){throw 'World opening was not recorded for recovery'}
 }
 if($scenario -eq 'startupfailed' -and -not(Test-Path (Join-Path $root 'network-maintenance'))){throw 'Startup failure lost pause marker'}
 Write-Output ('Passed: '+$scenario)
}
exit 0
