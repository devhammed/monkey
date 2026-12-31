# A missing file is reported at the require() call in this script.
try {
    require(DIR + "/missing.monkey");
} catch (err) {
    print("Could not load module:");
    print(err);
}

# An error while evaluating a module keeps the module's location and shows
# the require() call site in its trace.
try {
    require(DIR + "/failing.monkey");
} catch (err) {
    print("Module failed during evaluation:");
    print(err);
}

print("Both errors were handled.");
