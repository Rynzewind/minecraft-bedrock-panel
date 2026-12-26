param([Parameter(Mandatory)][string]$ArchivePath)
$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot '../setup-assets/Archive-Operations.ps1')
$m=Test-NNSnapshotArchive $ArchivePath
if(@($m.files).Count -ne 1 -or $m.files[0].path -ne 'payload.dat'){throw 'Large manifest changed payload listing.'}
'Large manifest accepted and payload verified by the Windows restore reader.'
