# Encode Monkey values as JSON. The optional maximum nesting depth defaults to 512.

profile = {
  "name": "Hammed",
  "active": true,
  "ratio": 0.75,
  "scores": [10, 20, 30],
  "metadata": null
};

print(json_encode(profile, 2));
