# Recover from a builtin error and inspect its source location.

settings = {};

try {
    settings = json_decode('{"port": }');
} catch (err) {
    print(err.kind, ": ", err.message);
    print("At ", err.file, ":", err.line, ":", err.column);
    settings = {"port": 8080};
} finally {
    print("Finished loading settings.");
}

print("Port: ", settings.port);
