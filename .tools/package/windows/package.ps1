# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
$ErrorActionPreference = 'Stop'

choco install nsis --version=3.11.0 --source=https://community.chocolatey.org/api/v2/ --allow-downgrade --yes --no-progress
if ($LASTEXITCODE -ne 0) { throw 'Could not provision NSIS' }

$root = (Resolve-Path '.build/package').Path
$name = $env:PACKAGE_NAME
$portable = "$root/dist/$name-portable.exe"
$installer = "$root/dist/$name-setup.exe"
Copy-Item "$root/bin/discreetfs.exe" $portable

$zipDir = New-Item -ItemType Directory "$root/portable"
Copy-Item $portable "$zipDir/discreetfs.exe"
Copy-Item 'LICENSES/GPL-3.0-or-later.txt' "$zipDir/LICENSE.txt"
Compress-Archive -Path "$zipDir/*" -DestinationPath "$root/dist/$name.zip"
Expand-Archive "$root/dist/$name.zip" "$root/extracted"
& "$root/extracted/discreetfs.exe" --version
if ($LASTEXITCODE -ne 0) { throw 'Portable executable failed' }

$nsis = "${env:ProgramFiles(x86)}\NSIS\makensis.exe"
& $nsis /NOCD "/DBINARY=$root/bin/discreetfs.exe" "/DINSTALLER=$installer" "/DVERSION=$env:PACKAGE_VERSION" .tools/package/windows/windows.nsi
if ($LASTEXITCODE -ne 0) { throw 'NSIS failed' }

$installDir = Join-Path $env:LOCALAPPDATA 'Programs\DiscreetFS Preview'
foreach ($attempt in 1..2) {
    $process = Start-Process -FilePath $installer -ArgumentList '/S' -Wait -PassThru
    if ($process.ExitCode -ne 0) { throw 'Installation failed' }
    & "$installDir/discreetfs.exe" --version
    if ($LASTEXITCODE -ne 0) { throw 'Installed executable failed' }
}
$process = Start-Process -FilePath "$installDir/uninstall.exe" -ArgumentList '/S' -Wait -PassThru
if ($process.ExitCode -ne 0 -or (Test-Path "$installDir/discreetfs.exe")) {
    throw 'Uninstallation failed'
}
