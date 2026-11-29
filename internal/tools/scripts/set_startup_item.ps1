# Active ou désactive un élément de démarrage comme le Gestionnaire des tâches
# (clé StartupApproved). Action réversible : rien n'est supprimé.
$base = 'Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved'
$item = Get-CimInstance Win32_StartupCommand | Where-Object { $_.Name -eq [string]$P.name } | Select-Object -First 1
if (-not $item) { return [ordered]@{ ok = $false; error = "Élément de démarrage '$($P.name)' introuvable." } }
$loc = $item.Location
$key = $null
if ($loc -like 'HKLM*' -and $loc -like '*Wow6432Node*') { $key = "HKLM:\$base\Run32" }
elseif ($loc -like 'HKLM*') { $key = "HKLM:\$base\Run" }
elseif ($loc -like 'HKU*' -or $loc -like 'HKCU*') { $key = "HKCU:\$base\Run" }
elseif ($loc -eq 'Common Startup') { $key = "HKLM:\$base\StartupFolder" }
elseif ($loc -eq 'Startup') { $key = "HKCU:\$base\StartupFolder" }
if (-not $key) { return [ordered]@{ ok = $false; error = "Emplacement non géré : $loc" } }
$vn = $item.Name
if ($loc -eq 'Startup' -or $loc -eq 'Common Startup') {
    $folder = if ($loc -eq 'Startup') { [Environment]::GetFolderPath('Startup') } else { [Environment]::GetFolderPath('CommonStartup') }
    $f = Get-ChildItem -LiteralPath $folder -ErrorAction SilentlyContinue | Where-Object { $_.BaseName -eq $item.Name } | Select-Object -First 1
    if ($f) { $vn = $f.Name }
}
$first = if ($P.enabled) { 0x02 } else { 0x03 }
$val = [byte[]]($first, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
if (-not (Test-Path $key)) { New-Item -Path $key -Force | Out-Null }
New-ItemProperty -Path $key -Name $vn -PropertyType Binary -Value $val -Force | Out-Null
[ordered]@{ ok = $true; name = $item.Name; enabled = [bool]$P.enabled; key = $key; value_name = $vn; location = $loc; note = 'Effet au prochain démarrage de session.' }
