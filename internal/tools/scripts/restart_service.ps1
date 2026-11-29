$s = Get-Service -Name ([string]$P.name) -ErrorAction SilentlyContinue
if (-not $s) { return [ordered]@{ ok = $false; error = "Service '$($P.name)' introuvable." } }
if ($s.Status -eq 'Running') { Restart-Service -Name $s.Name -Force } else { Start-Service -Name $s.Name }
Start-Sleep -Seconds 2
$s.Refresh()
[ordered]@{ ok = ($s.Status -eq 'Running'); name = $s.Name; display = $s.DisplayName; status = [string]$s.Status }
