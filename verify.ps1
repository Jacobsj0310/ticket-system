$BaseUrl = "http://localhost:8080"
$HeaderJson = @{"Content-Type" = "application/json"}

Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "Starting Ticket System API Verification..." -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan

# 1. Health Check
try {
    Write-Host "Checking /health endpoint..."
    $health = Invoke-RestMethod -Uri "$BaseUrl/health" -Method Get
    if ($health.status -eq "ok") {
        Write-Host "[PASS] Health check passed!" -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Health check returned unexpected status: $($health.status)" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "[FAIL] Health check failed to connect. Is the server running on $BaseUrl?" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    exit 1
}

# 2. Register User 1
$rand = Get-Random -Minimum 1000 -Maximum 9999
$username1 = "user_$rand"
$password = "password123"

Write-Host "Registering User 1 ($username1)..."
try {
    $regBody = @{ username = $username1; password = $password } | ConvertTo-Json
    $regRes = Invoke-RestMethod -Uri "$BaseUrl/auth/register" -Method Post -Headers $HeaderJson -Body $regBody
    Write-Host "[PASS] User 1 registered successfully (ID: $($regRes.id))" -ForegroundColor Green
} catch {
    Write-Host "[FAIL] Registration failed!" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    exit 1
}

# 3. Log In User 1
Write-Host "Logging in User 1..."
$token1 = ""
try {
    $loginBody = @{ username = $username1; password = $password } | ConvertTo-Json
    $loginRes = Invoke-RestMethod -Uri "$BaseUrl/auth/login" -Method Post -Headers $HeaderJson -Body $loginBody
    $token1 = $loginRes.token
    Write-Host "[PASS] Login successful! Token retrieved." -ForegroundColor Green
} catch {
    Write-Host "[FAIL] Login failed!" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    exit 1
}

$AuthHeader1 = @{
    "Authorization" = "Bearer $token1"
    "Content-Type" = "application/json"
}

# 4. Create Ticket as User 1
Write-Host "Creating a ticket as User 1..."
$ticketId = ""
try {
    $ticketBody = @{ title = "Test Ticket"; description = "Need database migration support" } | ConvertTo-Json
    $ticketRes = Invoke-RestMethod -Uri "$BaseUrl/tickets" -Method Post -Headers $AuthHeader1 -Body $ticketBody
    $ticketId = $ticketRes.id
    if ($ticketRes.status -eq "open") {
        Write-Host "[PASS] Ticket created successfully (ID: $ticketId, Status: $($ticketRes.status))" -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Ticket created but status was not 'open'. Status was: $($ticketRes.status)" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "[FAIL] Ticket creation failed!" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    exit 1
}

# 5. List Tickets for User 1
Write-Host "Listing tickets for User 1..."
try {
    $ticketsList = Invoke-RestMethod -Uri "$BaseUrl/tickets" -Method Get -Headers $AuthHeader1
    if ($ticketsList.Count -ge 1 -and $ticketsList[0].id -eq $ticketId) {
        Write-Host "[PASS] Ticket listed successfully!" -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Ticket list check failed!" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "[FAIL] Listing tickets failed!" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    exit 1
}

# 6. Retrieve User 1's Ticket by ID
Write-Host "Fetching ticket by ID..."
try {
    $ticketGet = Invoke-RestMethod -Uri "$BaseUrl/tickets/$ticketId" -Method Get -Headers $AuthHeader1
    if ($ticketGet.id -eq $ticketId) {
        Write-Host "[PASS] Fetching ticket by ID successful!" -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Fetched ticket ID did not match." -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "[FAIL] Fetching ticket by ID failed!" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    exit 1
}

# 7. Register and Log In User 2
$username2 = "user_2_$rand"
Write-Host "Registering and logging in User 2 ($username2)..."
$token2 = ""
try {
    $regBody2 = @{ username = $username2; password = $password } | ConvertTo-Json
    $regRes2 = Invoke-RestMethod -Uri "$BaseUrl/auth/register" -Method Post -Headers $HeaderJson -Body $regBody2
    
    $loginBody2 = @{ username = $username2; password = $password } | ConvertTo-Json
    $loginRes2 = Invoke-RestMethod -Uri "$BaseUrl/auth/login" -Method Post -Headers $HeaderJson -Body $loginBody2
    $token2 = $loginRes2.token
    Write-Host "[PASS] User 2 registered and logged in successfully!" -ForegroundColor Green
} catch {
    Write-Host "[FAIL] User 2 setup failed!" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    exit 1
}

$AuthHeader2 = @{
    "Authorization" = "Bearer $token2"
    "Content-Type" = "application/json"
}

# 8. Access User 1's Ticket as User 2 (Should fail with 403 Forbidden)
Write-Host "Attempting to retrieve User 1's ticket as User 2..."
try {
    $res = Invoke-WebRequest -Uri "$BaseUrl/tickets/$ticketId" -Method Get -Headers $AuthHeader2 -ErrorAction Stop
    Write-Host "[FAIL] User 2 successfully retrieved User 1's ticket! (Expected: 403 Forbidden)" -ForegroundColor Red
    exit 1
} catch {
    if ($_.Exception.Response.StatusCode -eq [System.Net.HttpStatusCode]::Forbidden) {
        Write-Host "[PASS] User 2 access rejected with 403 Forbidden as expected." -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Unexpected response code: $($_.Exception.Response.StatusCode)" -ForegroundColor Red
        exit 1
    }
}

# 9. Update User 1's Ticket Status as User 2 (Should fail with 403 Forbidden)
Write-Host "Attempting to update User 1's ticket status as User 2..."
try {
    $statusBody = @{ status = "in_progress" } | ConvertTo-Json
    $res = Invoke-WebRequest -Uri "$BaseUrl/tickets/$ticketId/status" -Method Patch -Headers $AuthHeader2 -Body $statusBody -ErrorAction Stop
    Write-Host "[FAIL] User 2 successfully updated User 1's ticket status! (Expected: 403 Forbidden)" -ForegroundColor Red
    exit 1
} catch {
    if ($_.Exception.Response.StatusCode -eq [System.Net.HttpStatusCode]::Forbidden) {
        Write-Host "[PASS] User 2 update rejected with 403 Forbidden as expected." -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Unexpected response code: $($_.Exception.Response.StatusCode)" -ForegroundColor Red
        exit 1
    }
}

# 10. Test Valid Status Transitions as User 1
# Flow: open -> in_progress (Success)
Write-Host "Transitioning ticket status: open -> in_progress..."
try {
    $statusBody = @{ status = "in_progress" } | ConvertTo-Json
    $res = Invoke-RestMethod -Uri "$BaseUrl/tickets/$ticketId/status" -Method Patch -Headers $AuthHeader1 -Body $statusBody
    if ($res.status -eq "in_progress") {
        Write-Host "[PASS] Successfully transitioned status to 'in_progress'" -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Status is not 'in_progress'. Status: $($res.status)" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "[FAIL] Failed to transition status to 'in_progress'!" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    exit 1
}

# Flow: in_progress -> open (Should fail with 400 Bad Request)
Write-Host "Attempting invalid transition: in_progress -> open..."
try {
    $statusBody = @{ status = "open" } | ConvertTo-Json
    $res = Invoke-WebRequest -Uri "$BaseUrl/tickets/$ticketId/status" -Method Patch -Headers $AuthHeader1 -Body $statusBody -ErrorAction Stop
    Write-Host "[FAIL] Transition 'in_progress -> open' succeeded! (Expected: 400 Bad Request)" -ForegroundColor Red
    exit 1
} catch {
    if ($_.Exception.Response.StatusCode -eq [System.Net.HttpStatusCode]::BadRequest) {
        Write-Host "[PASS] Transition rejected with 400 Bad Request as expected." -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Unexpected response code: $($_.Exception.Response.StatusCode)" -ForegroundColor Red
        exit 1
    }
}

# Flow: in_progress -> closed (Success)
Write-Host "Transitioning ticket status: in_progress -> closed..."
try {
    $statusBody = @{ status = "closed" } | ConvertTo-Json
    $res = Invoke-RestMethod -Uri "$BaseUrl/tickets/$ticketId/status" -Method Patch -Headers $AuthHeader1 -Body $statusBody
    if ($res.status -eq "closed") {
        Write-Host "[PASS] Successfully transitioned status to 'closed'" -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Status is not 'closed'. Status: $($res.status)" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "[FAIL] Failed to transition status to 'closed'!" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    exit 1
}

# Flow: closed -> in_progress (Should fail with 400 Bad Request)
Write-Host "Attempting invalid transition: closed -> in_progress..."
try {
    $statusBody = @{ status = "in_progress" } | ConvertTo-Json
    $res = Invoke-WebRequest -Uri "$BaseUrl/tickets/$ticketId/status" -Method Patch -Headers $AuthHeader1 -Body $statusBody -ErrorAction Stop
    Write-Host "[FAIL] Transition 'closed -> in_progress' succeeded! (Expected: 400 Bad Request)" -ForegroundColor Red
    exit 1
} catch {
    if ($_.Exception.Response.StatusCode -eq [System.Net.HttpStatusCode]::BadRequest) {
        Write-Host "[PASS] Transition rejected with 400 Bad Request as expected." -ForegroundColor Green
    } else {
        Write-Host "[FAIL] Unexpected response code: $($_.Exception.Response.StatusCode)" -ForegroundColor Red
        exit 1
    }
}

Write-Host "==========================================" -ForegroundColor Green
Write-Host "All API integration tests passed successfully!" -ForegroundColor Green
Write-Host "==========================================" -ForegroundColor Green

