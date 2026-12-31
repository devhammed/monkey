# Rest parameters gather extra arguments, and spread passes them on.
show = fn(label, ...args) {
    print(label, ": ", ...args)
}

values = [1, 2]
show("Values", ...values, 3)
print([...values, 3])

# Later hash entries override earlier entries with the same key.
defaults = {"host": "localhost", "port": 80}
settings = {...defaults, "port": 8080}
print(settings.host, ":", settings.port)
