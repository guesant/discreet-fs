# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
$ErrorActionPreference = 'Stop'

choco install nsis --version=3.11.0 --source=https://community.chocolatey.org/api/v2/ --allow-downgrade --yes --no-progress
if ($LASTEXITCODE -ne 0) { throw 'Could not provision NSIS' }

$root = (Resolve-Path '.build/package').Path
$name = $env:PACKAGE_NAME
$portable = "$root/dist/$name-portable.exe"
$installer = Join-Path $root "dist\$name-setup.exe"
$binary = (Resolve-Path "$root/bin/discreetfs.exe").Path
$license = (Resolve-Path 'LICENSES/GPL-3.0-or-later.txt').Path
Copy-Item $binary $portable

$zipDir = New-Item -ItemType Directory "$root/portable"
Copy-Item $portable "$zipDir/discreetfs.exe"
Copy-Item $license "$zipDir/LICENSE.txt"
Compress-Archive -Path "$zipDir/*" -DestinationPath "$root/dist/$name.zip"
Expand-Archive "$root/dist/$name.zip" "$root/extracted"
& "$root/extracted/discreetfs.exe" --version
if ($LASTEXITCODE -ne 0) { throw 'Portable executable failed' }

$nsis = "${env:ProgramFiles(x86)}\NSIS\makensis.exe"
& $nsis /NOCD "/DBINARY=$binary" "/DLICENSE=$license" "/DINSTALLER=$installer" "/DVERSION=$env:PACKAGE_VERSION" .tools/package/windows/windows.nsi
if ($LASTEXITCODE -ne 0) { throw 'NSIS failed' }

$installDir = Join-Path $env:LOCALAPPDATA 'Programs\DiscreetFS Preview'
foreach ($attempt in 1..2) {
    $process = Start-Process -FilePath $installer -ArgumentList '/S' -Wait -PassThru
    if ($process.ExitCode -ne 0) { throw 'Installation failed' }
    & "$installDir/discreetfs.exe" --version
    if ($LASTEXITCODE -ne 0) { throw 'Installed executable failed' }
}
if ($env:GITHUB_REF_TYPE -eq 'tag') {
    Copy-Item -Recurse $installDir "$root/setup-test"
}
$process = Start-Process -FilePath "$installDir/uninstall.exe" -ArgumentList '/S' -Wait -PassThru
if ($process.ExitCode -ne 0 -or (Test-Path "$installDir/discreetfs.exe")) {
    throw 'Uninstallation failed'
}
