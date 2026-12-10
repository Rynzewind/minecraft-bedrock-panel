$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot '../setup-assets/Runtime-Operations.ps1')
if(Test-NNWorldEnabled ([pscustomobject]@{disabled=$true})){throw 'Disabled world can start'}
if(-not(Test-NNWorldEnabled ([pscustomobject]@{disabled=$false}))){throw 'Enabled world blocked'}
if(-not(Test-NNWorldEnabled ([pscustomobject]@{}))){throw 'Legacy world blocked'}
$fixture=Join-Path ([IO.Path]::GetTempPath()) ('nn-disabled-runtime-'+[guid]::NewGuid().ToString('N'))
try{
 [IO.Directory]::CreateDirectory((Join-Path $fixture 'MultiServer'))|Out-Null
 @{interface_ip='127.0.0.1';listen='127.0.0.1:7551';servers=@(@{id='test';disabled=$true;backend='203.0.113.250:19138'})}|ConvertTo-Json -Depth 5|Set-Content (Join-Path $fixture 'MultiServer/config.json')
 function Get-CimInstance {param($ClassName);[pscustomobject]@{ExecutablePath=(Join-Path $fixture 'MultiServer\NetherNetMultiServer.exe');ProcessId=99}}
 function Get-NetTCPConnection {param($State)}
 function Get-NetIPAddress {param($AddressFamily);[pscustomobject]@{IPAddress='127.0.0.1'}}
 function Get-NetUDPEndpoint {[pscustomobject]@{LocalAddress='127.0.0.1';LocalPort=7551;OwningProcess=99}}
 $report=@(Get-NNRuntimeReport $fixture)
 if(@($report|Where-Object {$_.check -eq 'test world' -and $_.status -eq 'skipped'}).Count -ne 1){throw 'Disabled Test was probed instead of skipped'}
 if(@($report|Where-Object status -eq 'failed').Count){throw 'Disabled Test blocked readiness'}
}finally{if(Test-Path -LiteralPath $fixture){Remove-Item -LiteralPath $fixture -Recurse -Force}}
