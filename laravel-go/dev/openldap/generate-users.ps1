$ErrorActionPreference = 'Stop'
$out = Join-Path $PSScriptRoot '50-users.ldif'
$sb = [System.Text.StringBuilder]::new()

function Add-Line([string]$line) {
    [void]$sb.AppendLine($line)
}

function Add-Entry([string[]]$lines) {
    foreach ($line in $lines) { Add-Line $line }
    Add-Line ''
}

$departments = @(
    @{ Slug = 'engineering'; Name = 'Engineering'; Code = 'ENG'; Title = 'Engineer' },
    @{ Slug = 'sales';       Name = 'Sales';       Code = 'SAL'; Title = 'Sales Specialist' },
    @{ Slug = 'finance';     Name = 'Finance';     Code = 'FIN'; Title = 'Finance Specialist' },
    @{ Slug = 'hr';          Name = 'HR';          Code = 'HR';  Title = 'HR Specialist' },
    @{ Slug = 'operations';  Name = 'Operations';  Code = 'OPS'; Title = 'Operations Specialist' }
)

Add-Entry @(
    'dn: ou=departments,dc=example,dc=org',
    'objectClass: organizationalUnit',
    'ou: departments'
)

foreach ($d in $departments) {
    Add-Entry @(
        "dn: ou=$($d.Slug),ou=departments,dc=example,dc=org",
        'objectClass: organizationalUnit',
        "ou: $($d.Slug)",
        "description: $($d.Name) department"
    )
}

$users = @()
for ($i = 1; $i -le 50; $i++) {
    $dept = $departments[[math]::Floor(($i - 1) / 10)]
    $uid = 'user{0:D2}' -f $i
    $dn = "uid=$uid,ou=$($dept.Slug),ou=departments,dc=example,dc=org"
    $users += [pscustomobject]@{
        Index = $i
        UID = $uid
        DN = $dn
        Dept = $dept
    }

    Add-Entry @(
        "dn: $dn",
        'objectClass: inetOrgPerson',
        "uid: $uid",
        "cn: $($dept.Name) User $($i.ToString('D2'))",
        "sn: User$($i.ToString('D2'))",
        "givenName: User$($i.ToString('D2'))",
        "mail: $uid@example.org",
        "title: $($dept.Title)",
        "departmentNumber: $($dept.Code)",
        "employeeNumber: E$($i.ToString('D4'))",
        'userPassword: test123'
    )
}

Add-Entry @(
    'dn: ou=groups,dc=example,dc=org',
    'objectClass: organizationalUnit',
    'ou: groups'
)

function Add-Group([string]$cn, [string[]]$memberDNs, [string]$description) {
    $lines = @(
        "dn: cn=$cn,ou=groups,dc=example,dc=org",
        'objectClass: groupOfUniqueNames',
        "cn: $cn",
        "description: $description"
    )
    foreach ($dn in $memberDNs) {
        $lines += "uniqueMember: $dn"
    }
    Add-Entry $lines
}

foreach ($d in $departments) {
    $members = $users | Where-Object { $_.Dept.Slug -eq $d.Slug } | ForEach-Object { $_.DN }
    Add-Group $d.Slug $members "$($d.Name) department members"
}

Add-Group 'all-staff' ($users | ForEach-Object { $_.DN }) 'All staff'

Add-Group 'project-atlas' ($users | Where-Object { $_.Index -ge 1 -and $_.Index -le 15 } | ForEach-Object { $_.DN }) 'Project Atlas'
Add-Group 'project-orion' ($users | Where-Object { $_.Index -ge 10 -and $_.Index -le 25 } | ForEach-Object { $_.DN }) 'Project Orion'
Add-Group 'vpn-users' ($users | Where-Object { ($_.Index -ge 1 -and $_.Index -le 10) -or ($_.Index -ge 41 -and $_.Index -le 50) } | ForEach-Object { $_.DN }) 'VPN users'
Add-Group 'oncall' ($users | Where-Object { ($_.Index -ge 1 -and $_.Index -le 5) -or ($_.Index -ge 41 -and $_.Index -le 45) } | ForEach-Object { $_.DN }) 'On-call rotation'
Add-Group 'audit' ($users | Where-Object { $_.Index -ge 21 -and $_.Index -le 25 } | ForEach-Object { $_.DN }) 'Audit group'

[System.IO.File]::WriteAllText($out, $sb.ToString(), [System.Text.UTF8Encoding]::new($false))
Write-Host "generated $out"
Write-Host ("users: {0}, entries: {1}" -f $users.Count, (($sb.ToString() -split "`r?`n" | Where-Object { $_ -like 'dn: *' }).Count))
