<#
  Signs Lumen.exe with your own code-signing certificate, so Windows on THIS PC
  shows "Wesley Collins" as the publisher instead of "Unknown publisher", and
  removes the "downloaded from the internet" mark so it opens without a prompt.

  Run it with "Sign Lumen.cmd" (it asks for administrator rights once).
  Run it again after every new Lumen.exe: a signature belongs to one exact file.

  What it does:
    1. Creates a code-signing certificate "Wesley Collins" in your user store
       the first time (its private key cannot be exported).
    2. Trusts that certificate on this PC (Trusted Root + Trusted Publishers).
    3. Signs Lumen.exe (with a timestamp if the internet is available).
    4. Unblocks the file.
  Other PCs do not trust this certificate; see the README for public signing.
#>
param([string]$Exe = (Join-Path $PSScriptRoot 'Lumen.exe'))
$ErrorActionPreference = 'Stop'
try {
  if (-not ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw 'Please run this through "Sign Lumen.cmd" so it gets administrator rights.'
  }
  if (-not (Test-Path $Exe)) { throw "Lumen.exe was not found next to this script ($Exe)." }
  if (Get-Process -Name Lumen -ErrorAction SilentlyContinue) { throw 'Lumen is running. Close it (Power > Exit Lumen), then run this again.' }
  $subject = 'CN=Wesley Collins, O=Wesley Collins'
  $cert = Get-ChildItem Cert:\CurrentUser\My -CodeSigningCert | Where-Object { $_.Subject -eq $subject -and $_.NotAfter -gt (Get-Date) } |
    Sort-Object NotAfter -Descending | Select-Object -First 1
  if (-not $cert) {
    Write-Host 'Creating your code-signing certificate...'
    $cert = New-SelfSignedCertificate -Type CodeSigningCert -Subject $subject -FriendlyName 'Lumen code signing (Wesley Collins)' `
      -CertStoreLocation Cert:\CurrentUser\My -KeyExportPolicy NonExportable -KeyAlgorithm RSA -KeyLength 3072 `
      -HashAlgorithm SHA256 -NotAfter (Get-Date).AddYears(5)
  }
  $cer = Join-Path $env:TEMP 'lumen-signing.cer'
  Export-Certificate -Cert $cert -FilePath $cer | Out-Null
  foreach ($store in 'Root', 'TrustedPublisher') {
    if (-not (Get-ChildItem "Cert:\LocalMachine\$store" | Where-Object Thumbprint -eq $cert.Thumbprint)) {
      Import-Certificate -FilePath $cer -CertStoreLocation "Cert:\LocalMachine\$store" | Out-Null
    }
  }
  Remove-Item $cer -ErrorAction SilentlyContinue
  Write-Host 'Signing Lumen.exe...'
  $sig = Set-AuthenticodeSignature -FilePath $Exe -Certificate $cert -HashAlgorithm SHA256 -TimestampServer 'http://timestamp.digicert.com' -ErrorAction SilentlyContinue
  if (-not $sig -or $sig.Status -ne 'Valid') {
    $sig = Set-AuthenticodeSignature -FilePath $Exe -Certificate $cert -HashAlgorithm SHA256
  }
  Unblock-File $Exe
  $check = Get-AuthenticodeSignature $Exe
  if ($check.Status -eq 'Valid') {
    Write-Host ''
    Write-Host "Done. Lumen.exe is signed by $($check.SignerCertificate.GetNameInfo('SimpleName', $false)) and trusted on this PC." -ForegroundColor Green
  } else {
    Write-Host "Signing finished with status: $($check.Status) - $($check.StatusMessage)" -ForegroundColor Yellow
  }
} catch {
  Write-Host $_.Exception.Message -ForegroundColor Red
}
Write-Host ''
Read-Host 'Press Enter to close'
