$types = @{ 20 = 'DDR'; 21 = 'DDR2'; 24 = 'DDR3'; 26 = 'DDR4'; 34 = 'DDR5'; 30 = 'LPDDR4'; 35 = 'LPDDR5' }
$mods = @(Get-CimInstance Win32_PhysicalMemory | ForEach-Object {
        [ordered]@{
            slot         = $_.DeviceLocator
            bank         = $_.BankLabel
            capacity_gb  = [math]::Round($_.Capacity / 1GB, 0)
            type         = $types[[int]$_.SMBIOSMemoryType]
            speed_mhz    = $_.Speed
            configured_mhz = $_.ConfiguredClockSpeed
            manufacturer = ([string]$_.Manufacturer).Trim()
            part_number  = ([string]$_.PartNumber).Trim()
        }
    })
$arr = Get-CimInstance Win32_PhysicalMemoryArray | Select-Object -First 1
$os = Get-CimInstance Win32_OperatingSystem
$pf = @(Get-CimInstance Win32_PageFileUsage | ForEach-Object { [ordered]@{ path = $_.Name; size_mb = $_.AllocatedBaseSize; used_mb = $_.CurrentUsage; peak_mb = $_.PeakUsage } })
$diag = @(Get-WinEvent -FilterHashtable @{ LogName = 'System'; ProviderName = 'Microsoft-Windows-MemoryDiagnostics-Results' } -MaxEvents 5 -ErrorAction SilentlyContinue | ForEach-Object {
        [ordered]@{ date = $_.TimeCreated.ToString('s'); id = $_.Id; errors = ($_.Id -eq 1102 -or $_.Id -eq 1202); message = ([string]$_.Message -replace '\s+', ' ') }
    })
[ordered]@{
    modules           = $mods
    slots_total       = if ($arr) { $arr.MemoryDevices } else { $null }
    slots_used        = $mods.Count
    max_capacity_gb   = if ($arr -and $arr.MaxCapacityEx) { [math]::Round($arr.MaxCapacityEx / 1MB, 0) } elseif ($arr) { [math]::Round($arr.MaxCapacity / 1MB, 0) } else { $null }
    total_gb          = [math]::Round(($mods | Measure-Object -Property capacity_gb -Sum).Sum, 0)
    commit_used_gb    = [math]::Round(($os.TotalVirtualMemorySize - $os.FreeVirtualMemory) / 1MB, 1)
    commit_limit_gb   = [math]::Round($os.TotalVirtualMemorySize / 1MB, 1)
    pagefiles         = $pf
    memory_test_results = $diag
}
