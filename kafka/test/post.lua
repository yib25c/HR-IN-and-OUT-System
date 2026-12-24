-- 用法：DEVICE_KEY=... wrk -t4 -c100 -d10s -s post.lua http://localhost:8080/api/clock/
wrk.method = "POST"
wrk.body = '{"employee_id":"56ea2475-c67b-45cc-b728-b5a178f36101","access_time":"2025-05-18T10:30:00+08:00","direction":"IN","gate_type":"entry","gate_name":"AZ_door_1","access_result":"Admitted"}'
wrk.headers["Content-Type"] = "application/json"
wrk.headers["X-Device-Key"] = os.getenv("DEVICE_KEY")
