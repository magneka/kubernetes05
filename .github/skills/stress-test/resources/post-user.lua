wrk.method = "POST"
wrk.headers["Content-Type"] = "application/json"

counter = 0

request = function()
    counter = counter + 1
    local body = string.format(
        '{"name":"User %d","email":"user%d@stress.test","password_hash":"$2a$10$stresshash%d","enabled":true,"retries":0}',
        counter, counter, counter
    )
    return wrk.format(nil, nil, nil, body)
end
