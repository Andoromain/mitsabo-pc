# Activation officielle de Windows (slmgr) avec la clé du client ou la clé OEM du BIOS.
$key = [string]$P.key
if (-not $key) {
    $key = [string](Get-CimInstance SoftwareLicensingService).OA3xOriginalProductKey
    if (-not $key) { return [ordered]@{ ok = $false; error = 'Aucune clé fournie et aucune clé OEM dans le BIOS.' } }
}
$slmgr = "$env:SystemRoot\System32\slmgr.vbs"
$ipk = & cscript.exe //nologo $slmgr /ipk $key 2>&1 | Out-String
$ato = & cscript.exe //nologo $slmgr /ato 2>&1 | Out-String
$w = Get-CimInstance SoftwareLicensingProduct -Filter "ApplicationID='55c92734-d682-4d71-983e-d6ec3f16059f' AND PartialProductKey IS NOT NULL" | Select-Object -First 1
[ordered]@{
    ok          = ($w.LicenseStatus -eq 1)
    activated   = ($w.LicenseStatus -eq 1)
    partial_key = $w.PartialProductKey
    install_key = ($ipk -replace '\s+', ' ').Trim()
    activation  = ($ato -replace '\s+', ' ').Trim()
}
