$b = @(Get-CimInstance Win32_Battery -ErrorAction SilentlyContinue)
if (-not $b.Count) { return [ordered]@{ present = $false } }
function W($class) { try { @(Get-CimInstance -Namespace root\wmi -ClassName $class -ErrorAction Stop) } catch { @() } }
$static = W 'BatteryStaticData'
$full = W 'BatteryFullChargedCapacity'
$cyc = W 'BatteryCycleCount'
$stat = W 'BatteryStatus'
$design = if ($static.Count) { [double]$static[0].DesignedCapacity } else { $null }
$fullCap = if ($full.Count) { [double]$full[0].FullChargedCapacity } else { $null }
[ordered]@{
    present          = $true
    name             = $b[0].Name
    charge_pct       = $b[0].EstimatedChargeRemaining
    on_ac            = if ($stat.Count) { [bool]$stat[0].PowerOnline } else { $null }
    charging         = if ($stat.Count) { [bool]$stat[0].Charging } else { $null }
    design_mwh       = $design
    full_charge_mwh  = $fullCap
    health_pct       = if ($design -and $fullCap) { [math]::Round($fullCap / $design * 100, 0) } else { $null }
    cycle_count      = if ($cyc.Count) { $cyc[0].CycleCount } else { $null }
    runtime_min      = $b[0].EstimatedRunTime
    manufacturer     = if ($static.Count) { $static[0].ManufactureName } else { $null }
    chemistry        = $b[0].Chemistry
}
