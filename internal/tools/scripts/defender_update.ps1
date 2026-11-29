Update-MpSignature -ErrorAction Stop
$m = Get-MpComputerStatus
[ordered]@{ ok = $true; signatures_version = $m.AntivirusSignatureVersion; signatures_updated = $m.AntivirusSignatureLastUpdated.ToString('s') }
