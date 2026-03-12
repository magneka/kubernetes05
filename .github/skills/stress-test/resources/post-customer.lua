wrk.method = "POST"
wrk.headers["Content-Type"] = "application/json"

counter = 0

request = function()
    counter = counter + 1
    local body = string.format(
        '{"name":"Customer %d","email":"customer%d@stress.test","phone":"+1-555-%04d","address":"Street %d"}',
        counter, counter, counter % 10000, counter
    )
    return wrk.format(nil, nil, nil, body)
end
