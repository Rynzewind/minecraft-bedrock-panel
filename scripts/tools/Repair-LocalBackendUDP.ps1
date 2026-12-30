$ErrorActionPreference='Stop'
$repo=Split-Path $PSScriptRoot -Parent
$result=Join-Path $PSScriptRoot 'local-udp-repair-result.json'
$created=@()
try{
 $allowed=@(Get-NetIPAddress -AddressFamily IPv4|Where-Object {$_.AddressState -eq 'Preferred' -and $_.IPAddress -notlike '127.*'}|Select-Object -ExpandProperty IPAddress)
 $allowed=@($allowed|Sort-Object -Unique)
 if($allowed -notcontains '192.168.1.104'){throw 'Expected server host address changed; refuse repair'}
 $guards=@(Get-NetFirewallRule -PolicyStore ActiveStore -Group 'NetherNet-OnlineGuard-v1' -ErrorAction Stop|Where-Object {$_.Enabled -eq 'True' -and $_.Action -eq 'Block'})
 if($guards.Count -lt 3){throw 'Required host-only backend protection must remain active before adding local allowances'}
 $backup=Join-Path 'C:\MinecraftServers\MultiServer\backups' ('host-only-udp-'+(Get-Date -Format yyyyMMdd-HHmmss));New-Item -ItemType Directory -Path $backup|Out-Null
 $guards|Select-Object Name,Enabled,Direction,Action|ConvertTo-Json|Set-Content (Join-Path $backup 'guard-before.json')
 foreach($world in @('Survival','Creative','Test')){
  $program=Join-Path (Join-Path 'C:\MinecraftServers' $world) 'bedrock_server.exe'
  if(-not (Test-Path -LiteralPath $program)){throw 'Expected backend executable missing'}
  $name='NetherNet-HostOnlyUDP-'+$world
  $existing=Get-NetFirewallRule -Name $name -ErrorAction SilentlyContinue
  if($existing){$existing|Export-Clixml (Join-Path $backup ($name+'.xml'));throw 'Existing repair rule requires review; no blind overwrite'}
  New-NetFirewallRule -Name $name -DisplayName ('NetherNet local host UDP - '+$world) -Group 'NetherNet-HostOnlyUDP-v1' -Direction Inbound -Action Allow -Enabled True -Profile Any -Program $program -Protocol UDP -LocalPort Any -RemoteAddress $allowed -EdgeTraversalPolicy Block|Out-Null
  $created+=$name
 }
 foreach($name in $created){$rule=Get-NetFirewallRule -PolicyStore ActiveStore -Name $name; $remote=@(($rule|Get-NetFirewallAddressFilter).RemoteAddress);$ports=$rule|Get-NetFirewallPortFilter
  if($rule.Action -ne 'Allow' -or $rule.Direction -ne 'Inbound' -or $ports.Protocol -ne 'UDP' -or ($remote|Where-Object {$_ -notin $allowed}).Count){throw 'New local-only allowance did not match expected scope'}
 }
 foreach($guard in $guards){$now=Get-NetFirewallRule -Name $guard.Name -PolicyStore ActiveStore;if($now.Enabled -ne 'True' -or $now.Action -ne 'Block'){throw 'Existing external block was not preserved'}}
 @{success=$true;created=$created;remote_addresses=$allowed;external_block_rules_preserved=$true;backup=$backup;restarts=$false;time=(Get-Date -Format o)}|ConvertTo-Json -Depth 5|Set-Content $result
}catch{
 foreach($name in $created){Remove-NetFirewallRule -Name $name -ErrorAction SilentlyContinue}
 @{success=$false;message=$_.Exception.Message;rolled_back_created_rules=$created;time=(Get-Date -Format o)}|ConvertTo-Json|Set-Content $result
 exit 1
}