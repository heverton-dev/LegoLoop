param(
    [Parameter(Mandatory=$true)][string]$Action,
    [string]$ProjectId = ''
)
Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;

public class CredMan2 {
    [DllImport("advapi32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    public static extern bool CredRead(string target, int type, int flags, out IntPtr cred);

    [DllImport("advapi32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    public static extern bool CredWrite(ref CREDENTIAL cred, int flags);

    [DllImport("advapi32.dll")]
    public static extern void CredFree(IntPtr buffer);

    [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
    public struct CREDENTIAL {
        public int Flags;
        public int Type;
        [MarshalAs(UnmanagedType.LPWStr)]
        public string TargetName;
        [MarshalAs(UnmanagedType.LPWStr)]
        public string Comment;
        public long LastWritten;
        public int CredentialBlobSize;
        public IntPtr CredentialBlob;
        public int Persist;
        public int AttributeCount;
        public IntPtr Attributes;
        [MarshalAs(UnmanagedType.LPWStr)]
        public string TargetAlias;
        [MarshalAs(UnmanagedType.LPWStr)]
        public string UserName;
    }
}
"@

$Target = 'gemini:antigravity'
$Type   = 1
$Backup = 'C:\Users\trcnologia\Desktop\LegoLoop\docs\reports\2026-12-01_BACKUP_CREDENCIAL_GEMINI_ANTIGRAVITY.json'

function Read-Cred {
    $p = [IntPtr]::Zero
    if (-not [CredMan2]::CredRead($Target, $Type, 0, [ref]$p)) { throw 'ERRO_LEITURA' }
    $c = [Runtime.InteropServices.Marshal]::PtrToStructure($p, [type][CredMan2+CREDENTIAL])
    $bytes = New-Object byte[] $c.CredentialBlobSize
    [Runtime.InteropServices.Marshal]::Copy($c.CredentialBlob, $bytes, 0, $c.CredentialBlobSize)
    $txt = [Text.Encoding]::UTF8.GetString($bytes)
    $meta = @{ Flags=$c.Flags; Persist=$c.Persist; UserName=$c.UserName; Comment=$c.Comment; TargetAlias=$c.TargetAlias; Type=$c.Type }
    [CredMan2]::CredFree($p)
    return @{ Text=$txt; Meta=$meta }
}

function Write-Cred($txt, $meta) {
    $b = [Text.Encoding]::UTF8.GetBytes($txt)
    $blob = [Runtime.InteropServices.Marshal]::AllocHGlobal($b.Length)
    [Runtime.InteropServices.Marshal]::Copy($b, 0, $blob, $b.Length)
    $nc = New-Object CredMan2+CREDENTIAL
    $nc.Flags = $meta.Flags; $nc.Type = $meta.Type; $nc.TargetName = $Target
    $nc.Comment = $meta.Comment; $nc.CredentialBlobSize = $b.Length
    $nc.CredentialBlob = $blob; $nc.Persist = $meta.Persist
    $nc.AttributeCount = 0; $nc.Attributes = [IntPtr]::Zero
    $nc.TargetAlias = $meta.TargetAlias; $nc.UserName = $meta.UserName
    $w = [CredMan2]::CredWrite([ref]$nc, 0)
    [Runtime.InteropServices.Marshal]::FreeHGlobal($blob)
    if (-not $w) { throw 'ERRO_GRAVACAO' }
}

$cur = Read-Cred

if ($Action -eq 'restore') {
    $old = [IO.File]::ReadAllText($Backup, [Text.UTF8Encoding]::new($false))
    Write-Cred $old $cur.Meta
    Write-Output "RESTAURADO do backup"
} elseif ($Action -eq 'setproject') {
    $j = $cur.Text | ConvertFrom-Json
    $j | Add-Member -NotePropertyName 'project_id' -NotePropertyValue $ProjectId -Force
    Write-Cred ($j | ConvertTo-Json -Depth 20 -Compress) $cur.Meta
    Write-Output "PROJECT_ID=$ProjectId"
} elseif ($Action -eq 'clearproject') {
    $j = $cur.Text | ConvertFrom-Json
    $j.PSObject.Properties.Remove('project_id')
    Write-Cred ($j | ConvertTo-Json -Depth 20 -Compress) $cur.Meta
    Write-Output "PROJECT_ID removido"
} else {
    Write-Output "Acao invalida"; exit 1
}

$p2 = [IntPtr]::Zero
[CredMan2]::CredRead($Target, $Type, 0, [ref]$p2) | Out-Null
$c2 = [Runtime.InteropServices.Marshal]::PtrToStructure($p2, [type][CredMan2+CREDENTIAL])
$b2 = New-Object byte[] $c2.CredentialBlobSize
[Runtime.InteropServices.Marshal]::Copy($c2.CredentialBlob, $b2, 0, $c2.CredentialBlobSize)
$s2 = [Text.Encoding]::UTF8.GetString($b2)
[CredMan2]::CredFree($p2)
$j2 = $s2 | ConvertFrom-Json
Write-Output ("EMAIL=" + $j2.id_token_email)
Write-Output ("PROJECT_ID=" + $j2.project_id)
Write-Output ("HAS_TOKEN=" + [bool]($j2.token.refresh_token))
