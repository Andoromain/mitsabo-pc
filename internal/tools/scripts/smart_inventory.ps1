# Inventaire des disques + données SMART ATA brutes (décodées en Go).
$data = @{}; $th = @{}
try {
    Get-CimInstance -Namespace root\wmi -ClassName MSStorageDriver_FailurePredictData -ErrorAction Stop | ForEach-Object {
        $data[$_.InstanceName.ToLower()] = [Convert]::ToBase64String([byte[]]$_.VendorSpecific)
    }
} catch {}
try {
    Get-CimInstance -Namespace root\wmi -ClassName MSStorageDriver_FailurePredictThresholds -ErrorAction Stop | ForEach-Object {
        $th[$_.InstanceName.ToLower()] = [Convert]::ToBase64String([byte[]]$_.VendorSpecific)
    }
} catch {}
$pd = @{}
try { Get-PhysicalDisk -ErrorAction Stop | ForEach-Object { $pd[[int]$_.DeviceId] = $_ } } catch {}

$disks = @(Get-CimInstance Win32_DiskDrive | Sort-Object Index | ForEach-Object {
        $proc = $pd[[int]$_.Index]
        $key = ([string]$_.PNPDeviceID + '_0').ToLower()
        $rel = $null
        if ($proc) { try { $rel = $proc | Get-StorageReliabilityCounter -ErrorAction Stop } catch {} }
        [ordered]@{
            number         = [int]$_.Index
            model          = ([string]$_.Model).Trim()
            serial         = ([string]$_.SerialNumber).Trim()
            firmware       = ([string]$_.FirmwareRevision).Trim()
            interface      = [string]$_.InterfaceType
            bus            = if ($proc) { [string]$proc.BusType } else { $null }
            media          = if ($proc) { [string]$proc.MediaType } else { $null }
            size_gb        = [math]::Round($_.Size / 1GB, 0)
            windows_health = if ($proc) { [string]$proc.HealthStatus } else { [string]$_.Status }
            ata_data       = $data[$key]
            ata_thresholds = $th[$key]
            rel_temperature = if ($rel) { $rel.Temperature } else { $null }
            rel_wear        = if ($rel) { $rel.Wear } else { $null }
            rel_hours       = if ($rel) { $rel.PowerOnHours } else { $null }
            rel_read_errors = if ($rel) { $rel.ReadErrorsTotal } else { $null }
        }
    })
[ordered]@{ disks = $disks }
