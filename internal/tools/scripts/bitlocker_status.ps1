# Lecture seule. La clé de récupération n'est jamais affichée.
$st = @{ FullyDecrypted = 'Non chiffré'; FullyEncrypted = 'Chiffré'; EncryptionInProgress = 'Chiffrement en cours'; DecryptionInProgress = 'Déchiffrement en cours'; EncryptionPaused = 'Chiffrement en pause'; DecryptionPaused = 'Déchiffrement en pause' }
$vols = @()
try {
    $vols = @(Get-BitLockerVolume -ErrorAction Stop | ForEach-Object {
            $types = @($_.KeyProtector | ForEach-Object { [string]$_.KeyProtectorType })
            [ordered]@{
                drive          = $_.MountPoint
                type           = [string]$_.VolumeType
                protection     = [string]$_.ProtectionStatus
                status         = if ($st["$($_.VolumeStatus)"]) { $st["$($_.VolumeStatus)"] } else { [string]$_.VolumeStatus }
                encrypted_pct  = $_.EncryptionPercentage
                method         = [string]$_.EncryptionMethod
                protectors     = $types
                has_recovery_password = ($types -contains 'RecoveryPassword')
            }
        })
} catch {
    return [ordered]@{ available = $false; reason = 'BitLocker indisponible (édition Famille ou droits insuffisants).'; volumes = @() }
}
$dev = $null
try { $dev = (Get-CimInstance -Namespace root\cimv2\Security\MicrosoftVolumeEncryption -ClassName Win32_EncryptableVolume -ErrorAction Stop | Where-Object { $_.DriveLetter -eq $env:SystemDrive }).ProtectionStatus } catch {}
[ordered]@{
    available = $true
    volumes   = $vols
    any_encrypted = [bool]($vols | Where-Object { $_.protection -eq 'On' -or $_.encrypted_pct -gt 0 })
    note      = 'Avant toute mise à jour du BIOS, changement de carte mère ou de disque, s''assurer que le client possède sa clé de récupération (compte Microsoft : account.microsoft.com/devices/recoverykey).'
}
