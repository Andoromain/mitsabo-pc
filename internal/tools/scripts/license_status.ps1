# Lecture seule : état de la licence Windows et Office.
$status = @{ 0 = 'Non activé'; 1 = 'Activé'; 2 = 'Période de grâce initiale'; 3 = 'Période de grâce supplémentaire'; 4 = 'Grâce : licence non authentique'; 5 = 'Notification (non activé)'; 6 = 'Période de grâce prolongée' }
$prods = @(Get-CimInstance SoftwareLicensingProduct -Filter "PartialProductKey IS NOT NULL" | ForEach-Object {
        $app = if ($_.ApplicationID -eq '55c92734-d682-4d71-983e-d6ec3f16059f') { 'Windows' } else { 'Office / autre' }
        [ordered]@{
            product       = $app
            name          = $_.Name
            channel       = $_.ProductKeyChannel
            description   = $_.Description
            status_code   = [int]$_.LicenseStatus
            status        = $status[[int]$_.LicenseStatus]
            grace_days    = [math]::Round($_.GracePeriodRemaining / 1440, 0)
            partial_key   = $_.PartialProductKey
            kms_server    = $_.KeyManagementServiceMachine
        }
    })
$svc = Get-CimInstance SoftwareLicensingService
$oem = [string]$svc.OA3xOriginalProductKey
$win = $prods | Where-Object { $_.product -eq 'Windows' } | Select-Object -First 1
[ordered]@{
    windows_activated = ($win -and $win.status_code -eq 1)
    windows           = $win
    products          = $prods
    oem_key_in_bios   = [bool]$oem
    oem_key_partial   = if ($oem) { $oem.Substring($oem.Length - 5) } else { $null }
    oem_key_edition   = [string]$svc.OA3xOriginalProductKeyDescription
    edition           = (Get-CimInstance Win32_OperatingSystem).Caption
}
