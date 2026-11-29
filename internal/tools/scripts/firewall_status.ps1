$profiles = @(Get-NetFirewallProfile -ErrorAction Stop | ForEach-Object {
        [ordered]@{ profile = [string]$_.Name; enabled = [bool]$_.Enabled; inbound = [string]$_.DefaultInboundAction; outbound = [string]$_.DefaultOutboundAction }
    })
$active = @(Get-NetConnectionProfile -ErrorAction SilentlyContinue | ForEach-Object { [ordered]@{ interface = $_.InterfaceAlias; network = $_.Name; category = [string]$_.NetworkCategory } })
$third = @()
try { $third = @(Get-CimInstance -Namespace root\SecurityCenter2 -ClassName FirewallProduct -ErrorAction Stop | ForEach-Object { $_.displayName }) } catch {}
$allowIn = 0
try { $allowIn = @(Get-NetFirewallRule -Enabled True -Direction Inbound -Action Allow -ErrorAction Stop).Count } catch {}
[ordered]@{ profiles = $profiles; active_networks = $active; third_party = $third; inbound_allow_rules = $allowIn }
