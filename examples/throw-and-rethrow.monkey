# Run with --uncaught to see the original location, call trace, and exit status 1.

validate_port = fn(port) {
    if (port < 1) {
        throw error("port must be positive", "ValidationError");
    }
    return port;
};

load_port = fn() {
    try {
        return validate_port(0);
    } catch (err) {
        if (err.kind == "ValidationError") {
            print("Invalid port; rethrowing.");
        }
        throw err;
    }
};

if (ARGV[1] == "--uncaught") {
    load_port();
} else {
    try {
        load_port();
    } catch (err) {
        print(err);
    }
}
