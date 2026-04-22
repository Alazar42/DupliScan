# Windows Distribution with winget (Free)

This project can be distributed on Windows for free using GitHub Releases + winget community manifests.

## 1) Build and package

Run this from PowerShell in the project root:

- Command: ./scripts/release-windows.ps1 -Version 0.1.0

Generated files:
- dist/windows/dupliscan_0.1.0_windows_amd64.zip
- dist/windows/dupliscan_0.1.0_windows_amd64.sha256

## 2) Create a GitHub release

1. Push a git tag, for example: v0.1.0
2. Create a release on GitHub for the same tag.
3. Upload the zip file from dist/windows.
4. Copy the SHA256 from the .sha256 file.

## 3) Fill winget manifest templates

Manifest templates are in:
- winget/manifests/Melkam/DupliScan/0.1.0/

Update placeholders:
- Alazar42
- InstallerSha256 in Melkam.DupliScan.installer.yaml

## 4) Submit to winget-pkgs

1. Fork https://github.com/microsoft/winget-pkgs
2. Copy the 3 manifest files into this path inside your fork:
   manifests/m/Melkam/DupliScan/0.1.0/
3. Commit and open a pull request.

After merge, users can install with:

winget install Melkam.DupliScan

## Notes

- Keep PackageVersion, release tag, zip file name, and manifest folder in sync.
- For next versions, duplicate the 0.1.0 folder and update values.
- winget distribution is free.
