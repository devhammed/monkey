item = "temporary"
arr = [10, 20, 30]
profile = {"name": "Monkey", "active": true}

del item, arr[0], profile["name"]
print(arr)     # [20, 30]
print(profile) # {active: true}
