$alias = [string]$P.adapter
if (-not $alias) {
    $cfg = Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway } | Select-Object -First 1
    $alias = $cfg.InterfaceAlias
}
if (-not (Get-NetAdapter -Name $alias -ErrorAction SilentlyContinue)) { return [ordered]@{ ok = $false; error = "Carte réseau « $alias » introuvable." } }
$before = @((Get-DnsClientServerAddress -InterfaceAlias $alias -AddressFamily IPv4).ServerAddresses)
switch ([string]$P.mode) {
    'cloudflare' { Set-DnsClientServerAddress -InterfaceAlias $alias -ServerAddresses @('1.1.1.1', '1.0.0.1') }
    'google' { Set-DnsClientServerAddress -InterfaceAlias $alias -ServerAddresses @('8.8.8.8', '8.8.4.4') }
    default { Set-DnsClientServerAddress -InterfaceAlias $alias -ResetServerAddresses }
}
Clear-DnsClientCache
$after = @((Get-DnsClientServerAddress -InterfaceAlias $alias -AddressFamily IPv4).ServerAddresses)
[ordered]@{ ok = $true; adapter = $alias; before = $before; after = $after; note = 'Pour revenir en arrière : mode « auto » (DNS fournis par la box).' }
