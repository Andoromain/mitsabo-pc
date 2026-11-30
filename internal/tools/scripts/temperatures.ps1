$zones = @()
try {
    $zones = @(Get-CimInstance -Namespace root\wmi -ClassName MSAcpi_ThermalZoneTemperature -ErrorAction Stop | ForEach-Object {
            [ordered]@{ zone = $_.InstanceName; celsius = [math]::Round($_.CurrentTemperature / 10 - 273.15, 1) }
        })
} catch {}
$disks = @()
try {
    $disks = @(Get-PhysicalDisk | ForEach-Object {
            $r = $null; try { $r = $_ | Get-StorageReliabilityCounter -ErrorAction Stop } catch {}
            if ($r -and $r.Temperature) { [ordered]@{ disk = $_.FriendlyName; celsius = $r.Temperature; max_celsius = $r.TemperatureMax } }
        })
} catch {}
$gpu = @()
$smi = Get-Command nvidia-smi.exe -ErrorAction SilentlyContinue
if (-not $smi) { $cur = "$env:ProgramFiles\NVIDIA Corporation\NVSMI\nvidia-smi.exe"; if (Test-Path $cur) { $smi = $cur } }
if ($smi) {
    try {
        $gpu = @(& $smi --query-gpu=name,temperature.gpu,utilization.gpu,fan.speed --format=csv,noheader,nounits 2>$null | ForEach-Object {
                $f = $_ -split ',\s*'
                [ordered]@{ name = $f[0]; celsius = [int]$f[1]; load_pct = [int]$f[2]; fan_pct = $f[3] }
            })
    } catch {}
}
[ordered]@{
    acpi_zones = $zones
    disks      = $disks
    gpus       = $gpu
    note       = 'Windows n''expose pas toujours la température du processeur (dépend de la carte mère). Les zones ACPI sont une approximation.'
}
