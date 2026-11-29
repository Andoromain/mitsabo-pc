$vols = @(Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3' | ForEach-Object {
        $pct = if ($_.Size) { [math]::Round($_.FreeSpace / $_.Size * 100, 0) } else { $null }
        [ordered]@{
            drive    = $_.DeviceID
            label    = $_.VolumeName
            fs       = $_.FileSystem
            size_gb  = [math]::Round($_.Size / 1GB, 1)
            free_gb  = [math]::Round($_.FreeSpace / 1GB, 1)
            free_pct = $pct
        }
    })
$phys = @()
try {
    $phys = @(Get-PhysicalDisk | ForEach-Object {
            $d = $_
            $rel = $null
            try { $rel = $d | Get-StorageReliabilityCounter -ErrorAction Stop } catch {}
            [ordered]@{
                name          = $d.FriendlyName
                media         = [string]$d.MediaType
                bus           = [string]$d.BusType
                size_gb       = [math]::Round($d.Size / 1GB, 0)
                health        = [string]$d.HealthStatus
                status        = ($d.OperationalStatus -join ', ')
                temperature_c = if ($rel) { $rel.Temperature } else { $null }
                wear_pct      = if ($rel) { $rel.Wear } else { $null }
                read_errors   = if ($rel) { $rel.ReadErrorsTotal } else { $null }
                write_errors  = if ($rel) { $rel.WriteErrorsTotal } else { $null }
                power_on_hours = if ($rel) { $rel.PowerOnHours } else { $null }
            }
        })
} catch {}
$smart = @()
try {
    $smart = @(Get-CimInstance -Namespace root\wmi -ClassName MSStorageDriver_FailurePredictStatus -ErrorAction Stop |
        ForEach-Object { [ordered]@{ instance = $_.InstanceName; predict_failure = $_.PredictFailure } })
} catch {}
[ordered]@{ volumes = $vols; physical = $phys; smart_predict = $smart }
