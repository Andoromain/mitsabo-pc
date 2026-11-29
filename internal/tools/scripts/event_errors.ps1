$days = 7
if ($P.days) { $days = [int]$P.days }
$start = (Get-Date).AddDays(-$days)
$ev = @(Get-WinEvent -FilterHashtable @{ LogName = 'System', 'Application'; Level = 1, 2; StartTime = $start } -MaxEvents 500 -ErrorAction SilentlyContinue)
$groups = @($ev | Group-Object { "$($_.ProviderName)|$($_.Id)" } | Sort-Object Count -Descending | Select-Object -First 25 | ForEach-Object {
        $e = $_.Group[0]
        $msg = [string]$e.Message
        if ($msg.Length -gt 220) { $msg = $msg.Substring(0, 220) + '…' }
        [ordered]@{
            source  = $e.ProviderName
            id      = $e.Id
            log     = $e.LogName
            count   = $_.Count
            last    = $e.TimeCreated.ToString('s')
            message = ($msg -replace '\s+', ' ')
        }
    })
# Événements critiques connus (comptés sur les 30 derniers jours).
$crit = @(Get-WinEvent -FilterHashtable @{ LogName = 'System'; StartTime = (Get-Date).AddDays(-30); Id = 41, 1001, 6008, 7, 51, 153, 55, 129 } -ErrorAction SilentlyContinue)
function Count-Crit($provider, [int[]]$ids) {
    @($crit | Where-Object { $_.ProviderName -like $provider -and $ids -contains $_.Id }).Count
}
[ordered]@{
    period_days      = $days
    total_errors     = $ev.Count
    top              = $groups
    critical_30d     = [ordered]@{
        unexpected_shutdown_kernel_power_41 = Count-Crit 'Microsoft-Windows-Kernel-Power' 41
        bsod_bugcheck_1001                  = Count-Crit '*BugCheck*' 1001
        dirty_shutdown_6008                 = Count-Crit 'EventLog' 6008
        disk_bad_block_7                    = Count-Crit 'disk' 7
        disk_paging_error_51                = Count-Crit 'disk' 51
        disk_io_retried_153                 = Count-Crit 'disk' 153
        ntfs_corruption_55                  = Count-Crit 'Ntfs' 55
        storport_reset_129                  = Count-Crit '*stor*' 129
    }
}
