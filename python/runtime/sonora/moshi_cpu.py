"""Load Moshi without mapping the entire 7B checkpoint as a writable Torch storage."""


def load_packed(info, log):
    import torch

    log("Loading Moshi one layer at a time with 4-bit CPU projections…")
    with torch.device("meta"):
        model = info.get_moshi(device="meta", load_weight=False)
    return assign_packed(model, info.moshi_weights)


def assign_packed(model, filename):
    import ml_dtypes  # Register BF16 with NumPy before opening the checkpoint.
    import torch
    from safetensors import safe_open

    from .weights import PackedWeight, projections

    targets = {f"{name}.{attr}": (layer, attr) for name, layer, attr in projections(model)}
    expected = model.state_dict()
    state = {}
    packed = {}
    # NumPy copies individual arrays instead of opening a writable Torch storage
    # for the full file. Let Moshi's own attention hooks split legacy weights.
    with safe_open(str(filename), framework="numpy") as checkpoint:
        def read(name):
            array = checkpoint.get_tensor(name)
            if array.dtype == ml_dtypes.bfloat16:
                return torch.from_numpy(array.view("int16")).view(torch.bfloat16)
            tensor = torch.from_numpy(array)
            return tensor.bfloat16() if tensor.is_floating_point() else tensor

        def assign(name, tensor):
            if name in targets:
                if tensor.shape != expected[name].shape:
                    raise ValueError(f"Unexpected shape for {name}: {tensor.shape}")
                packed[name] = PackedWeight(tensor, "cpu")
                state[name] = expected[name]
            else:
                state[name] = tensor

        remaining = set(checkpoint.keys())
        for path, layer in model.named_modules():
            if not path.endswith(".self_attn"):
                continue
            prefix = path + "."
            keys = [key for key in remaining if key.startswith(prefix)]
            layer.load_state_dict({key[len(prefix):]: read(key) for key in keys}, assign=True)
            remaining.difference_update(keys)
            for key, value in layer.state_dict().items():
                assign(prefix + key, value)
            # Release the unpacked attention tensors before the next layer.
            layer.to_empty(device="meta")
        for name in sorted(remaining):
            assign(name, read(name))

    model.load_state_dict(state, assign=True)
    for name, weight in packed.items():
        layer, attr = targets[name]
        delattr(layer, attr)
        setattr(layer, attr, weight)
    return model.eval()
