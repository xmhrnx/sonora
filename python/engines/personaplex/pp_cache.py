"""Metal streaming caches for NVIDIA's pinned Moshi fork."""


def install(transformer, rotate):
    """Keep ring cursors on the host. CUDA graphs still use the original caches."""
    if issubclass(transformer.RingKVCache, _Slices):
        return

    class Ring(_Slices, transformer.RingKVCache):
        pass

    class Pinned(_Slices, transformer.PinnedRingKVCache):
        def pin(self, n):
            super().pin(n)
            self.prefix = int(n)

    for cls in (Ring, Pinned):
        cls.result = transformer.KVCacheResult
        cls.rotate = staticmethod(rotate)
    transformer.RingKVCache = Ring
    transformer.PinnedRingKVCache = Pinned


class _Slices:
    """Avoid a GPU to CPU copy of the entire cache per index_copy_ call."""

    cursor = prefix = 0
    positions = None

    def reset(self):
        super().reset()
        self.cursor = self.prefix = 0
        if self.positions is not None:
            self.positions.fill_(-1)

    def complete(self, k, v):
        import torch

        if self.positions is None:
            self.positions = torch.full((self.capacity,), -1, device=k.device, dtype=torch.long)
        end = self.cursor + k.shape[2]
        n = self.prefix
        # Each single-frame write is one contiguous time slice per head.
        # Multi-frame prefill can cross the end of the ring.
        src = 0
        while self.cursor < end:
            slot = n + (self.cursor - n) % (self.capacity - n)
            size = min(self.capacity - slot, end - self.cursor)
            dest = slice(slot, slot + size)
            self.cache[0, :, :, dest].copy_(k[:, :, src:src + size])
            self.cache[1, :, :, dest].copy_(v[:, :, src:src + size])
            if size == 1:
                self.positions[dest].fill_(self.cursor)
            else:
                self.positions[dest] = torch.arange(self.cursor, self.cursor + size, device=k.device)
            self.cursor += size
            src += size
        self.end_offset.fill_(end)
        # Until the ring wraps, pinned keys already occupy the correct
        # positions. After that, rotate only the actual prefix.
        if n and end > self.capacity:
            self.positions[:n].copy_(self._pin_slots[:n] + (end - self.capacity))
            keys = self.rotate(self.pinned_keys[:, :, :n], self.positions[:1], self.max_period)
            self.cache[0, :, :, :n].copy_(keys)
        return self.result(self.cache[0], self.cache[1], self.positions)
