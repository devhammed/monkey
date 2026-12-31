# Read from this script without modifying it, and close the file before returning.

read_prefix = fn(path) {
    file = open(path);
    try {
        return read(file, 32);
    } finally {
        close(file);
        print("File closed.");
    }
};

prefix = read_prefix(FILE);
print("Read ", len(prefix), " bytes.");
