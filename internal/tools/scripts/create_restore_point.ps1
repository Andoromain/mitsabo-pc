$before = Get-Date
$desc = 'Mitsabo PC'
if ($P.description) { $desc = [string]$P.description }
$warn = $null
try {
    Checkpoint-Computer -Description $desc -RestorePointType MODIFY_SETTINGS -WarningVariable w -WarningAction SilentlyContinue
    if ($w) { $warn = ($w | ForEach-Object { $_.Message }) -join ' ' }
} catch {
    return [ordered]@{ created = $false; error = $_.Exception.Message; hint = 'La protection du système est peut-être désactivée sur C: (Propriétés système > Protection du système).' }
}
$last = Get-ComputerRestorePoint -ErrorAction SilentlyContinue | Sort-Object SequenceNumber -Descending | Select-Object -First 1
$lastDate = $null
if ($last) { $lastDate = [Management.ManagementDateTimeConverter]::ToDateTime($last.CreationTime) }
$created = ($lastDate -and $lastDate -ge $before.AddMinutes(-1))
[ordered]@{
    created          = [bool]$created
    last_point_date  = if ($lastDate) { $lastDate.ToString('s') } else { $null }
    last_point_desc  = if ($last) { $last.Description } else { $null }
    warning          = $warn
    note             = if (-not $created) { 'Windows limite à un point de restauration par 24 h : le dernier point existant sert de sauvegarde.' } else { $null }
}
