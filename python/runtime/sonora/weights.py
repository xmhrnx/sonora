"""Weight-only compression for the Moshi and PersonaPlex transformers.

Keep the checkpoint on the host while packing one projection at a time.
A full precision copy on the GPU can already exceed its dedicated memory.
"""

GROUP = 32


class PackedWeight:
    """Inference-only weight for both nn.Linear and Moshi's direct F.linear calls."""

    def __init__(self, weight, device):
        import torch

        self.dtype = weight.dtype
        self.shape = weight.shape
        rows, cols = self.shape
        # Quantize small groups independently. The matrix kernel adds the
        # midpoint after multiplying signed 4-bit values by their scales.
        groups = weight.to(torch.float32, copy=True).reshape(rows, -1, GROUP)
        lo, hi = torch.aminmax(groups, dim=-1, keepdim=True)
        scale = (hi - lo).clamp_min_(1e-6) / 15
        levels = groups.sub_(lo).div_(scale).round_().clamp_(0, 15).reshape(rows, cols)
        stats = torch.cat((scale, lo + 8 * scale), dim=-1).transpose(0, 1).contiguous()
        self.stats = stats.to(device=device, dtype=self.dtype)
        self.device = self.stats.device
        # Older CUDA and CPU builds take one int32 per value. Modern
        # CUDA and Metal pack the even column into the high nibble.
        if device == "cpu" and hasattr(torch, "_convert_weight_to_int4pack_for_cpu"):
            self.data = torch._convert_weight_to_int4pack_for_cpu(levels.int(), 8)
            self.mm = torch._weight_int4pack_mm_for_cpu
        else:
            if torch.__version__.startswith(("2.3.", "2.4.")) or device == "cpu":
                values = levels.int()
            else:
                values = levels.byte()
                values = (values[:, ::2] << 4) | values[:, 1::2]
            self.data = torch._convert_weight_to_int4pack(values.to(device), 8)
            self.mm = torch._weight_int4pack_mm

    @classmethod
    def __torch_function__(cls, func, types, args=(), kwargs=None):
        import torch

        if func is not torch.nn.functional.linear:
            return NotImplemented
        x, weight = args[:2]
        matrix = x.reshape(-1, weight.shape[1]).contiguous()
        result = weight.mm(matrix, weight.data, GROUP, weight.stats)
        bias = args[2] if len(args) > 2 else (kwargs or {}).get("bias")
        if bias is not None:
            result = result + bias
        return result.view(*x.shape[:-1], weight.shape[0])


def projections(model):
    """Moshi uses separate per-step linears. NVIDIA slices depth attention
    weights by hand, so those must stay as ordinary tensors.
    """
    for name, layer in model.named_modules():
        if not name.startswith(("transformer.layers.", "depformer.layers.")):
            continue
        if name.endswith(".self_attn") and hasattr(layer, "in_proj_weight") and not layer.weights_per_step:
            attr = "in_proj_weight"
        elif name.endswith((".linear_in", ".linear_out", ".self_attn.out_proj")) and not (
            name.startswith("depformer.") and name.endswith(".self_attn.out_proj")
        ):
            attr = "weight"
        elif ".self_attn.in_projs." in name or ".self_attn.out_projs." in name:
            attr = "weight"
        else:
            continue
        weight = getattr(layer, attr)
        if not (weight.shape[0] % 32 or weight.shape[1] % 128):
            yield name, layer, attr


def pack_model(model, device, host_layers):
    for name, layer, attr in projections(model):
        if name.startswith(host_layers):
            continue
        packed = PackedWeight(getattr(layer, attr), device)
        delattr(layer, attr)
        setattr(layer, attr, packed)


def supported(device):
    """Probe the installed kernel and packing layout before loading the model."""
    import torch

    if device == "cuda" and not torch.cuda.is_bf16_supported():
        return False
    if device == "mps" and not torch._C._dispatch_has_kernel_for_dispatch_key(
        "aten::_convert_weight_to_int4pack", "MPS"
    ):
        return False
    # Use a known, exactly representable pattern to catch incompatible
    # layouts, including a swapped order within each pair of columns.
    w = (torch.arange(32 * 128).view(32, 128) % 16 - 8).bfloat16()
    x = torch.eye(128, dtype=w.dtype)[:4].to(device)
    packed = PackedWeight(w, device)
    return torch.equal(torch.nn.functional.linear(x, packed).cpu(), w[:, :4].T)
