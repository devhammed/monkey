# Decode JSON into Monkey values. The optional maximum nesting depth defaults to 512.

payload = json_decode('{"user":{"name":"Hammed"},"ratio":0.75,"roles":["admin","author"]}', 2);

print(payload["user"]["name"]);
print(payload["ratio"]);
print(payload["roles"]);
