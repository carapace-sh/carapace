from xonsh.completers.completer import add_one_completer
from xonsh.completers.tools import contextual_command_completer

@contextual_command_completer
def _example_completer(context):
    """carapace completer for example"""
    if context.completing_command('example'):
        import os
        carapace_state = os.path.join('/run/user/1000', 'carapace', 'state', '1000', str(os.getpid()))
        try:
            os.makedirs(carapace_state, mode=0o700, exist_ok=True)
            with open(os.path.join(carapace_state, 'aliases'), 'w') as f: f.write('\n'.join(__xonsh__.aliases.keys()))
            with open(os.path.join(carapace_state, 'builtins'), 'w') as f: f.write('\n'.join(sorted(set(vars(__xonsh__.builtins).keys()) | set(dir(__import__('builtins'))))))
            with open(os.path.join(carapace_state, 'functions'), 'w') as f: f.write('\n'.join(k for k, v in __xonsh__.ctx.items() if callable(v)))
            with open(os.path.join(carapace_state, 'variables'), 'w') as f: f.write('\n'.join(__xonsh__.env.keys()))
        except Exception:
            pass

        from json import loads
        from xonsh.completers.tools import sub_proc_get_output, RichCompletion

        output, _ = sub_proc_get_output(
            'example', '_carapace', 'xonsh',
            CARAPACE_COMPLINE=context.words_before_cursor + " " + context.raw_prefix, CARAPACE_STATE_DIR=carapace_state,
        )

        try:
            result = {RichCompletion(c["Value"], display=c["Display"], description=c["Description"], prefix_len=len(context.raw_prefix), append_closing_quote=False, style=c["Style"]) for c in loads(output)}
        except:
            result = {}
        if len(result) == 0:
            raise StopIteration
        return result

add_one_completer('example', _example_completer, 'start')

