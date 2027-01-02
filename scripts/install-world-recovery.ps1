param([string]$Directory='C:\MinecraftServers\MultiServer')
$ErrorActionPreference='Stop'
$exe=Join-Path $Directory 'NetherNetWatch.exe'
if(!(Test-Path $exe) -or !(Test-Path (Join-Path $Directory 'NetherNetMultiServer.exe'))){throw 'Missing binaries'}
$user=[Security.Principal.WindowsIdentity]::GetCurrent().Name
$name='NetherNet-WorldRecovery'
$action=New-ScheduledTaskAction -Execute $exe -WorkingDirectory $Directory
$trigger=New-ScheduledTaskTrigger -AtLogOn -User $user
$settings=New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([timespan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -MultipleInstances IgnoreNew -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
$principal=New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Limited
Register-ScheduledTask -TaskName $name -Action $action -Trigger $trigger -Settings $settings -Principal $principal
Start-ScheduledTask -TaskName $name
