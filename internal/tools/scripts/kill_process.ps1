$p = Get-Process -Id ([int]$P.pid) -ErrorAction SilentlyContinue
if (-not $p) { return [ordered]@{ ok = $false; error = "Aucun processus avec le PID $($P.pid)" } }
if ($p.ProcessName -ne [string]$P.name) {
    return [ordered]@{ ok = $false; error = "Le PID $($P.pid) correspond à '$($p.ProcessName)', pas à '$($P.name)'. Rien n'a été arrêté." }
}
Stop-Process -Id $p.Id -Force
Start-Sleep -Milliseconds 500
[ordered]@{ ok = $true; stopped = $p.ProcessName; pid = $p.Id; still_running = [bool](Get-Process -Id $p.Id -ErrorAction SilentlyContinue) }
