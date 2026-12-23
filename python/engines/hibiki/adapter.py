from sonora.kyutai import Kyutai


class Engine(Kyutai):
    models = ("hibiki-1b", "hibiki-2b")

    def prepare(self, options):
        super().prepare(options)
        self.eos_sent = False
        self.eos = self.checkpoint.get_text_tokenizer().eos_id()

    def generate(self, codes):
        # Signal the end of a recording once, then let the translation
        # finish on silence until Hibiki returns its text stop token.
        if self.input_ended and not self.eos_sent:
            codes = codes.new_full(codes.shape, self.mimi.cardinality)
            self.eos_sent = True
        tokens = super().generate(codes)
        if self.eos_sent and tokens is not None:
            self.finished = tokens[0, 0, 0].item() == self.eos
        return tokens
