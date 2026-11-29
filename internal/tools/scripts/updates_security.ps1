$hf = @(Get-HotFix -ErrorAction SilentlyContinue | Where-Object { $_.InstalledOn } | Sort-Object InstalledOn -Descending)
$last = if ($hf.Count -gt 0) { $hf[0].InstalledOn } else { $null }
$pending = $false
$reasons = @()
if (Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending') { $pending = $true; $reasons += 'CBS' }
if (Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired') { $pending = $true; $reasons += 'WindowsUpdate' }
$pfr = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager' -Name PendingFileRenameOperations -ErrorAction SilentlyContinue).PendingFileRenameOperations
if ($pfr) { $pending = $true; $reasons += 'PendingFileRename' }
$wu = Get-Service wuauserv -ErrorAction SilentlyContinue
$def = $null
try {
    $m = Get-MpComputerStatus -ErrorAction Stop
    $def = [ordered]@{
        antivirus_enabled   = $m.AntivirusEnabled
        realtime_protection = $m.RealTimeProtectionEnabled
        signatures_updated  = $m.AntivirusSignatureLastUpdated.ToString('s')
        signatures_age_days = $m.AntivirusSignatureAge
        quick_scan_age_days = $m.QuickScanAge
    }
} catch {}
$av = @()
try { $av = @(Get-CimInstance -Namespace root\SecurityCenter2 -ClassName AntiVirusProduct -ErrorAction Stop | ForEach-Object { $_.displayName }) } catch {}
[ordered]@{
    last_update_date    = if ($last) { $last.ToString('yyyy-MM-dd') } else { $null }
    days_since_update   = if ($last) { [int]((Get-Date) - $last).TotalDays } else { $null }
    recent_hotfixes     = @($hf | Select-Object -First 5 | ForEach-Object { [ordered]@{ id = $_.HotFixID; date = $_.InstalledOn.ToString('yyyy-MM-dd') } })
    reboot_pending      = $pending
    reboot_reasons      = $reasons
    wuauserv_status     = if ($wu) { [string]$wu.Status } else { $null }
    defender            = $def
    antivirus_products  = $av
}
