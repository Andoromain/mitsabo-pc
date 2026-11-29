$name = [string]$P.name
$a = Get-NetAdapter -Name $name -ErrorAction SilentlyContinue
if (-not $a) { return [ordered]@{ ok = $false; error = "Carte « $name » introuvable." } }
Restart-NetAdapter -Name $name -Confirm:$false
Start-Sleep -Seconds 8
$a = Get-NetAdapter -Name $name
[ordered]@{ ok = ($a.Status -eq 'Up'); adapter = $name; status = [string]$a.Status; speed = $a.LinkSpeed }
