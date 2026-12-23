"""Load Moshi without mapping the entire 7B checkpoint as a writable Torch storage."""


def load_packed(info, log):
    import torch

    log("Loading Moshi one tensor at a time with 4-bit CPU projections…")
    with torch.device("meta"):
        model = info.get_moshi(device="meta", load_weight=False)
    return assign_packed(model, info.moshi_weights)


def assign_packed(model, filename):
    import ml_dtypes  # Register BF16 with NumPy before opening the checkpoint.
    import torch
    from safetensors import safe_open

    from .weights import PackedWeight, projections

    targets = {f"{name}.{attr}": (layer, attr) for name, layer, attr in projections(model)}
    state = model.state_dict()
    packed = {}
    # NumPy's reader copies each requested tensor separately. Keep the small
    # weights, and release each large source as soon as it has been packed.
    with safe_open(str(filename), framework="numpy") as checkpoint:
        if set(checkpoint.keys()) != set(state):
            raise ValueError("Unexpected Moshi checkpoint keys")
        for name in checkpoint.offset_keys():
            expected = state[name]
            array = checkpoint.get_tensor(name)
            if array.shape != tuple(expected.shape):
                raise ValueError(f"Unexpected shape for {name}: {array.shape}")
            if array.dtype == ml_dtypes.bfloat16:
                tensor = torch.from_numpy(array.view("int16")).view(torch.bfloat16)
            else:
                tensor = torch.from_numpy(array)
            tensor = tensor.to(expected.dtype)
            if name in targets:
                packed[name] = PackedWeight(tensor, "cpu")
            else:
                state[name] = tensor
            del tensor, array

    model.load_state_dict(state, assign=True)
    for name, weight in packed.items():
        layer, attr = targets[name]
        delattr(layer, attr)
        setattr(layer, attr, weight)
    return model.eval()
