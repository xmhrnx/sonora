"""Choose storage before moving any of the 7B model to the GPU."""

import math

from .weights import GROUP, pack_model, projections, supported


def auto_layers(model, packed, available):
    """Reserve room for the codec, graph capture and temporary tensors."""
    total = sum(w.numel() * w.element_size() for w in model.parameters())
    layers = model.transformer.layers
    if packed:
        for _, layer, attr in projections(model):
            w = getattr(layer, attr)
            total -= w.numel() * (w.element_size() - 0.5 - 4 / GROUP)
    # Two BF16 tensors per layer for the key/value cache, plus pinned keys.
    cache = (2 * model.context + 512) * model.dim * 2
    total += len(layers) * cache
    layer_bytes = sum(w.numel() * w.element_size() for w in layers[0].parameters())
    if packed:
        layer_bytes *= (0.5 + 4 / GROUP) / 2
    deficit = total + 1.5 * 1024**3 - available
    return min(len(layers), max(0, math.ceil(deficit / (layer_bytes + cache))))


def place(model, device, count, packed):
    """Keep a contiguous suffix on the CPU, transferring only activations."""
    layers = model.transformer.layers
    count = min(count, len(layers))
    first = len(layers) - count
    if packed:
        prefixes = tuple(f"transformer.layers.{i}." for i in range(first, len(layers)))
        pack_model(model, device, prefixes)
    if not count:
        return model.to(device)

    # Never stage the offloaded layers on the GPU, even during startup.
    model.transformer.layers = layers[:first]
    try:
        model.to(device)
    finally:
        model.transformer.layers = layers

    def to_host(module, args):
        return (args[0].cpu(), *args[1:])

    def to_device(module, args, output):
        return output.to(device)

    layers[first].register_forward_pre_hook(to_host)
    layers[-1].register_forward_hook(to_device)
    model._sonora_offload = True
    return model


def configure_stream(generator):
    """Mixed CPU/GPU calls cannot be captured in a CUDA graph."""
    state = generator._streaming_state
    state.graphed_main.disable = True
    if hasattr(state, "graphed_embeddings"):
        state.graphed_embeddings.disable = True
    # Kyutai sends a single device mask to every layer on reset. NVIDIA's
    # fork has no masks and resets each layer in place.
    if hasattr(state, "reset_callback"):
        def reset(mask):
            host = mask.cpu()
            for child in generator.lm_model.get_streaming_state().values():
                child.reset(host if child.device.type == "cpu" else mask)

        state.reset_callback = reset


def load_model(loader, device, options, log):
    request = options.get("ram_layers", "auto")
    if request not in ("auto", "0", "8", "16", "24", "32"):
        raise ValueError("Invalid RAM offload setting")
    compress = options.get("precision", "auto") == "auto"
    if device == "cpu":
        request = "0"
    if not compress and request == "0":
        return loader(device)

    import torch

    available = torch.cuda.mem_get_info()[0] if device == "cuda" else None
    packed = False
    if compress and (available is None or available < 20 * 1024**3):
        try:
            packed = supported(device)
        except (AttributeError, RuntimeError) as exc:
            log(f"4-bit kernel unavailable ({exc})")
        if not packed:
            log("Using full precision. Reinstall the engine for updated kernels.")

    log("Loading transformer weights into host memory…")
    model = loader("cpu")
    if request == "auto":
        count = auto_layers(model, packed, available) if available is not None else 0
    else:
        count = int(request)
    precision = "4-bit projections" if packed else "Full precision"
    if device == "cpu":
        log(f"{precision} · all transformer layers in RAM")
    else:
        log(f"{precision} · {count}/{len(model.transformer.layers)} transformer layers in RAM")
    return place(model, device, count, packed)
