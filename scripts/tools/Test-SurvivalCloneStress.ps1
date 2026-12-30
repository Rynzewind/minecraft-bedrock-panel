param(
 [string]$AdminScript,
 [string]$OutputDirectory,
 [ValidateRange(30,3600)][int]$SoakSeconds=300,
 [switch]$CleanupOnly
)
$ErrorActionPreference='Stop'
if(-not $AdminScript -or -not $OutputDirectory){throw 'AdminScript and OutputDirectory required'}
$root='C:\MinecraftServers\Test'
New-Item -ItemType Directory -Path $OutputDirectory -Force|Out-Null
$samples=[Collections.Generic.List[object]]::new()
$runs=[Collections.Generic.List[object]]::new()
$script:p=$null
function States { @(& $AdminScript -Method servers.list) }
function CheckGate {
 $s=States
 $sur=$s|Where-Object ID -eq survival
 $test=$s|Where-Object ID -eq test
 if(-not $sur -or $sur.Players -ne 0){throw 'DEFERRED: Survival players present or state unavailable'}
 if(-not $test.Disabled){throw 'Test must be disabled for console ownership'}
 if($test.PID -ne 0 -and (-not $script:p -or $test.PID -ne $script:p.Id)){
  if(Get-Process -Id $test.PID -ErrorAction SilentlyContinue){throw 'Unexpected Test process; refusing console ownership'}
 }
 $free=(Get-CimInstance Win32_OperatingSystem).FreePhysicalMemory*1KB
 if($free -lt 1500MB){throw 'ABORT: less than 1.5GiB free RAM'}
}
function Command([string]$text){
 if($script:p.HasExited){throw 'Test process exited unexpectedly'}
 $script:p.StandardInput.WriteLine($text); $script:p.StandardInput.Flush()
 Add-Content -LiteralPath (Join-Path $OutputDirectory 'commands.log') -Value ((Get-Date -Format o)+' '+$text)
}
function Drain {
 foreach($stream in @('out','err')){
  $key='read'+$stream
  $task=Get-Variable -Name $key -Scope Script -ValueOnly
  while($task.IsCompleted){
   $line=$task.GetAwaiter().GetResult()
   if($null -eq $line){break}
   Add-Content -LiteralPath $script:log -Value $line
   if($line -match 'Server started\.'){$script:ready=$true}
   if($line -match '\[Watchdog\]|Unhandled critical exception') {throw "WATCHDOG: $line"}
   $reader=if($stream -eq 'out'){$script:p.StandardOutput}else{$script:p.StandardError}
   $task=$reader.ReadLineAsync(); Set-Variable -Name $key -Scope Script -Value $task
  }
 }
}
function Observe([int]$seconds,[string]$phase){
 $until=[DateTime]::UtcNow.AddSeconds($seconds)
 $next=[DateTime]::MinValue
 while([DateTime]::UtcNow -lt $until){
  Drain
  if($script:p.HasExited){throw 'Test process exited during observation'}
  if([DateTime]::UtcNow -ge $next){
   CheckGate
   $script:p.Refresh()
   $samples.Add([pscustomobject]@{UTC=[DateTime]::UtcNow.ToString('o');Phase=$phase;PID=$script:p.Id;CPUSeconds=$script:p.TotalProcessorTime.TotalSeconds;WorkingSetBytes=$script:p.WorkingSet64;PrivateBytes=$script:p.PrivateMemorySize64})
   if($script:ready){Command 'time query gametime'}
   $next=[DateTime]::UtcNow.AddSeconds(5)
  }
  Start-Sleep -Milliseconds 200
 }
}
function StopOwned {
 if($script:p -and -not $script:p.HasExited){
  $script:p.StandardInput.WriteLine('stop'); $script:p.StandardInput.Flush()
  $end=[DateTime]::UtcNow.AddSeconds(45)
  while(-not $script:p.HasExited -and [DateTime]::UtcNow -lt $end){try{Drain}catch{}; Start-Sleep -Milliseconds 200}
  if(-not $script:p.HasExited){throw 'Owned Test process did not stop; manual inspection required'}
 }
 if($script:p){try{Drain}catch{}; $script:p.Dispose(); $script:p=$null}
}
$result=[ordered]@{StartedUTC=[DateTime]::UtcNow.ToString('o');Status='Running';Scope='Test clone only';PlayerDrivenPathsExercised=$false;Runs=$runs;Error=$null}
try{
 for($cycle=1;$cycle -le 3;$cycle++){
  CheckGate
  $script:log=Join-Path $OutputDirectory "cycle-$cycle.log"
  [IO.File]::WriteAllText($script:log,'')
  $script:ready=$false
  $si=[Diagnostics.ProcessStartInfo]::new()
  $si.FileName=Join-Path $root 'bedrock_server.exe';$si.WorkingDirectory=$root
  $si.UseShellExecute=$false;$si.CreateNoWindow=$true
  $si.RedirectStandardInput=$true;$si.RedirectStandardOutput=$true;$si.RedirectStandardError=$true
  $script:p=[Diagnostics.Process]::new();$script:p.StartInfo=$si
  $began=[DateTime]::UtcNow
  if(-not $script:p.Start()){throw 'Could not launch Test'}
  $script:readout=$script:p.StandardOutput.ReadLineAsync();$script:readerr=$script:p.StandardError.ReadLineAsync()
  while(-not $script:ready -and ([DateTime]::UtcNow-$began).TotalSeconds -lt 150){Observe 1 "cold-start-$cycle"}
  if(-not $script:ready){throw 'Startup readiness timeout'}
  $runs.Add([pscustomobject]@{Cycle=$cycle;PID=$script:p.Id;ReadySeconds=([DateTime]::UtcNow-$began).TotalSeconds})
  Write-Output "Cycle $cycle ready"
  if($CleanupOnly){
   Command 'tickingarea add circle 20000 200 20000 2 stress_cleanup true'
   Observe 15 'cleanup-load'
   Command 'kill @e[type=zombie,x=20000,y=128,z=20000,r=160]'
   Command 'kill @e[type=cow,x=20000,y=128,z=20000,r=160]'
   Command 'tickingarea remove stress_cleanup'
   Observe 5 'cleanup-confirmation'
   StopOwned
   $result.Status='Cleanup completed; not a stress-test pass'
   break
  }
  Observe 30 "idle-$cycle"
  if($cycle -eq 3){
   # All modifications are confined to a disposable, remote area of the Test copy.
   Command 'tickingarea add circle 20000 200 20000 2 stress_a true'
   Command 'tickingarea add circle 20256 200 20000 2 stress_b true'
   Observe 15 'chunk-load'
   Command 'fill 19984 199 19984 20015 199 20015 stone'
   Command 'fill 19984 200 19984 20015 205 20015 air'
   Command 'fill 19984 206 19984 20015 206 20015 stone'
   for($n=0;$n -lt 160;$n++){
    if($n%10 -eq 0){CheckGate;Drain}
    $x=19986+($n%27);$z=19986+([int][Math]::Floor($n/27)%27)
    $kind=if($n%2 -eq 0){'zombie'}else{'cow'}
    Command "summon minecraft:$kind $x 200 $z"
    Command "tag @e[type=$kind,tag=!stress_probe,x=$x,y=200,z=$z,r=2,c=1] add stress_probe"
    Start-Sleep -Milliseconds 100
   }
   Command 'testfor @e[tag=stress_probe]'
   Write-Output 'Bounded entity/chunk soak started'
   Observe $SoakSeconds '160-entity-two-area-soak'
   Command 'kill @e[tag=stress_probe]'
   Command 'kill @e[type=zombie,x=20000,y=128,z=20000,r=160]'
   Command 'kill @e[type=cow,x=20000,y=128,z=20000,r=160]'
   Command 'tickingarea remove stress_a'; Command 'tickingarea remove stress_b'
   Observe 20 'recovery'
  }
  StopOwned
  Write-Output "Cycle $cycle stopped cleanly"
 }
 if(-not $CleanupOnly){$result.Status='Completed automated tier; real-client addon paths still pending'}
}catch{$result.Status='Incomplete';$result.Error=$_.Exception.Message;Write-Output $result.Error}
finally{
 try{StopOwned}catch{$result.Status='Incomplete';$result.Error=([string]$result.Error)+'; '+$_.Exception.Message}
 $result.CompletedUTC=[DateTime]::UtcNow.ToString('o')
 $result|ConvertTo-Json -Depth 8|Set-Content -LiteralPath (Join-Path $OutputDirectory 'Result.json') -Encoding utf8
 $samples|Export-Csv -LiteralPath (Join-Path $OutputDirectory 'Process-Samples.csv')
}
