$output = "project_dump.txt"
$scriptName = Split-Path -Leaf $PSCommandPath

$excludedDirs = @(
    ".git",
    ".idea",
    ".vscode",
    "node_modules",
    "__pycache__",
    "bin",
    "obj"
)

$excludedFiles = @(
    ".env",
    ".env.*"
)

$files = Get-ChildItem -Path . -Recurse -File | Where-Object {
    $relativePath = $_.FullName.Substring((Get-Location).Path.Length + 1)

    $_.Name -ne $scriptName -and
    $_.Name -ne $output -and
    $_.Name -notin $excludedFiles -and
    -not ($excludedDirs | Where-Object {
        $relativePath -like "$_\*" -or
        $relativePath -like "*\$_\*"
    })
} | Sort-Object FullName


# ============================================================
# СТРУКТУРА
# ============================================================

"PROJECT STRUCTURE" | Out-File $output -Encoding utf8
"=================" | Out-File $output -Append -Encoding utf8
"" | Out-File $output -Append -Encoding utf8

foreach ($file in $files) {
    $relativePath = $file.FullName.Substring((Get-Location).Path.Length + 1)
    $relativePath | Out-File $output -Append -Encoding utf8
}


# ============================================================
# СОДЕРЖИМОЕ ФАЙЛОВ
# ============================================================

"" | Out-File $output -Append -Encoding utf8
"" | Out-File $output -Append -Encoding utf8
"FILE CONTENTS" | Out-File $output -Append -Encoding utf8
"=============" | Out-File $output -Append -Encoding utf8

foreach ($file in $files) {

    $relativePath = $file.FullName.Substring((Get-Location).Path.Length + 1)

    "" | Out-File $output -Append -Encoding utf8
    ("=" * 80) | Out-File $output -Append -Encoding utf8
    "FILE: $relativePath" | Out-File $output -Append -Encoding utf8
    ("=" * 80) | Out-File $output -Append -Encoding utf8
    "" | Out-File $output -Append -Encoding utf8

    try {
        $content = Get-Content $file.FullName -Raw -Encoding utf8
        $content | Out-File $output -Append -Encoding utf8
    }
    catch {
        "[BINARY OR UNREADABLE FILE - CONTENT SKIPPED]" |
            Out-File $output -Append -Encoding utf8
    }
}

Write-Host "Готово!"
Write-Host "Файлов обработано: $($files.Count)"
Write-Host "Результат: $output"