wrk.method = "POST"
wrk.headers["Content-Type"] = "application/json"

counter = 0

request = function()
    counter = counter + 1
    local body = string.format(
        '{"name":"Product %d","description":"Stress test product","price":%.2f,"quantity":%d}',
        counter, math.random(1, 9999) / 100, math.random(1, 500)
    )
    return wrk.format(nil, nil, nil, body)
end
