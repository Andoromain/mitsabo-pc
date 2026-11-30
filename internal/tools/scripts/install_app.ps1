# Télécharge (ou reprend sur la clé) l'installeur officiel d'un logiciel,
# vérifie sa signature numérique, puis l'installe en silencieux pour tous
# les utilisateurs. Paramètres : app (entrée du catalogue), cache_dir,
# use_cache, force, download_only.
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
$a = $P.app
$out = [ordered]@{ id = $a.id; name = $a.name; status = $null; version = $null; from_cache = $false; download_mb = $null; exit_code = $null; reboot = $false; error = $null }

function Get-AppVersion {
    if ($a.appx) {
        $proc = Get-AppxPackage -AllUsers -Name $a.appx -ErrorAction SilentlyContinue | Sort-Object Version -Descending | Select-Object -First 1
        if ($proc) { return [string]$proc.Version }
        $pp = Get-AppxProvisionedPackage -Online -ErrorAction SilentlyContinue | Where-Object { $_.DisplayName -eq $a.appx } | Select-Object -First 1
        if ($pp) { return [string]$pp.Version }
        return $null
    }
    $keys = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*', 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*', 'HKCU:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*'
    $e = Get-ItemProperty $keys -ErrorAction SilentlyContinue | Where-Object { $_.DisplayName -match $a.detect } | Select-Object -First 1
    if ($e) { if ($e.DisplayVersion) { return [string]$e.DisplayVersion } else { return 'installé' } }
    return $null
}

function Test-Signed($f) {
    $s = Get-AuthenticodeSignature $f
    if ($s.Status -ne 'Valid') { return "signature invalide ($($s.Status))" }
    if ($s.SignerCertificate.Subject -notmatch $a.signer) { return "signé par un éditeur inattendu : $($s.SignerCertificate.Subject)" }
    return $null
}

$before = Get-AppVersion
if ($before -and -not $P.force -and -not $P.download_only) {
    $out.status = 'déjà installé'; $out.version = $before
    return $out
}

New-Item -ItemType Directory -Path $P.cache_dir -Force | Out-Null
$file = Join-Path $P.cache_dir $a.file
$fresh = (Test-Path $file) -and ((Get-Date) - (Get-Item $file).LastWriteTime).TotalDays -lt 30
if ($P.use_cache -and $fresh -and -not (Test-Signed $file)) {
    $out.from_cache = $true
} else {
    try {
        $wc = New-Object System.Net.WebClient
        $wc.Headers.Add('User-Agent', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) MitsaboPC')
        $wc.DownloadFile($a.url, "$file.part")
        Move-Item "$file.part" $file -Force
    } catch {
        Remove-Item "$file.part" -Force -ErrorAction SilentlyContinue
        $out.status = 'échec'; $out.error = "Téléchargement impossible : $($_.Exception.InnerException.Message)$($_.Exception.Message)"
        return $out
    }
}
$out.download_mb = [math]::Round((Get-Item $file).Length / 1MB, 1)
$bad = Test-Signed $file
if ($bad) {
    Remove-Item $file -Force -ErrorAction SilentlyContinue
    $out.status = 'échec'; $out.error = "Installeur refusé : $bad"
    return $out
}
if ($P.download_only) { $out.status = 'téléchargé'; $out.version = $before; return $out }

# Start-Process -Wait attendrait aussi les processus laissés en arrière-plan
# par l'installeur (mise à jour automatique, navigateur lancé) : on attend
# seulement le processus d'installation, avec une limite de 15 minutes.
try {
    if ($a.kind -eq 'msi') {
        $log = Join-Path $env:TEMP "mitsabo_$($a.id).log"
        $proc = Start-Process msiexec.exe -ArgumentList @('/i', "`"$file`"", '/qn', '/norestart', '/l*v', "`"$log`"") -PassThru
    } else {
        $proc = Start-Process $file -ArgumentList $a.args -PassThru
    }
    $h = $proc.Handle  # garde le handle : nécessaire pour lire ExitCode ensuite
    if (-not $proc.WaitForExit(15 * 60 * 1000)) {
        $out.status = 'échec'; $out.error = "L'installeur ne s'est pas terminé en 15 minutes (fenêtre ou question en attente ?)."
        return $out
    }
    $out.exit_code = $proc.ExitCode
} catch {
    $out.status = 'échec'; $out.error = $_.Exception.Message
    return $out
}
$out.reboot = ($proc.ExitCode -eq 3010 -or $proc.ExitCode -eq 1641)
# Certains installeurs (Opera, Teams) terminent en arrière-plan : attente courte.
$v = $null
for ($i = 0; $i -lt 24 -and -not $v; $i++) { $v = Get-AppVersion; if (-not $v) { Start-Sleep -Seconds 5 } }
$out.version = $v
if ($v -and ($proc.ExitCode -in 0, 3010, 1641)) {
    $out.status = if ($before -and $before -ne $v) { "mis à jour ($before -> $v)" } else { 'installé' }
} elseif ($v -and $v -eq $before) {
    $out.status = 'déjà à jour'; $out.error = "Réinstallation refusée par l'installeur (code $($proc.ExitCode)) : la même version est déjà présente."
} elseif ($v) {
    $out.status = 'installé'; $out.error = "code de sortie $($proc.ExitCode)"
} else {
    $out.status = 'échec'; $out.error = "Installation non détectée (code de sortie $($proc.ExitCode))."
}
$out
