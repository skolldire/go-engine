def handler(event, context):
    return {"total_cents": event["quantity"] * 725}
