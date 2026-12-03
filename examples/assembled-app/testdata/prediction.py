import json
import os


def model_fn(model_dir):
    with open(os.path.join(model_dir, "parameters.json"), encoding="utf-8") as file:
        return json.load(file)


def transform_fn(model, input_data, content_type, accept):
    request = json.loads(input_data.decode("utf-8"))
    score = (
        model["intercept"]
        + model["wait_weight"] * request["wait_minutes"]
        + model["reopen_weight"] * request["reopen_count"]
    )
    return json.dumps({"score": score}), "application/json"
