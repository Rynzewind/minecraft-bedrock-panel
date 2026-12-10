param([string]$FixtureRoot)
$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot '../setup-assets/Setup-Wizard.ps1')
$form=New-NNSetupWindow
function Get-NNWizardRoot {$FixtureRoot}
function Get-NNWizardPackage {[pscustomobject]@{hashes='fixture'}}
function Get-NNWizardAdapter {[pscustomobject]@{primary_ip='10.42.8.9';prefix_length=20}}
function Get-NNRestoreSummary {param([string]$ArchivePath);'Fixture saved servers and addons'}
function Confirm-NNRestorePlan {param([string]$Summary);return $true}
$script:deployed=$false
function Install-NNWizardTools {param($Root,$Package);$script:deployed=$true}
function Invoke-NNArchive {param([string[]]$Arguments);$addresses=$Arguments[5]|ConvertFrom-Json;if($Arguments.Count -ne 6 -or $Arguments[0] -ne '--restore-worlds' -or $addresses.creative -ne '10.42.9.246' -or $addresses.survival -ne '10.42.9.247' -or $addresses.test -ne '10.42.9.239'){throw ('Wizard lost world addresses: '+($Arguments -join '|'))}}
Set-NNWizardWorlds @([pscustomobject]@{id='creative';name='Creative'},[pscustomobject]@{id='survival';name='Survival'},[pscustomobject]@{id='test';name='Test'})
$script:WizardWorldFields.test.Text='10.42.9.239'

Set-NNWizardWorlds @([pscustomobject]@{id='creative';name='Creative'},[pscustomobject]@{id='survival';name='Survival'},[pscustomobject]@{id='test';name='Test'},[pscustomobject]@{id='fourth';name='Fourth';backend='10.42.9.238:19142'})
if($script:WizardWorldFields.Count -ne 4 -or $script:WizardWorldFields.fourth.Text -ne '10.42.9.238' -or $script:WizardWorldFields.test.Text -ne '10.42.9.239'){throw 'Configured world controls did not preserve inputs'}
try{$script:WizardFields.creative.Text='10.42.9.246';$script:WizardFields.survival.Text='10.42.9.247';$script:WizardFields.archive.Text='fixture.zip';Invoke-NNWizardAction 'restore';if(-not $script:deployed){throw $script:WizardFields.status.Text}}finally{$form.Dispose()}
