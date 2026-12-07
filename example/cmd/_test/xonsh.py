from xonsh.completers.completer import add_one_completer
from xonsh.completers.tools import contextual_command_completer

@contextual_command_completer
def _example_completer(context):
    """carapace completer for example"""
    if context.completing_command('example'):
        from json import loads
        from xonsh.completers.tools import sub_proc_get_output, RichCompletion
    
        output, _ = sub_proc_get_output(
            'example', '_carapace', 'xonsh',
            CARAPACE_COMPLINE=context.words_before_cursor + " " + context.raw_prefix,
        )

        try:
            result = {RichCompletion(c["Value"], display=c["Display"], description=c["Description"], prefix_len=len(context.raw_prefix), append_closing_quote=False, style=c["Style"]) for c in loads(output)}
        except:
            result = {}
        if len(result) == 0:
            raise StopIteration
        return result

add_one_completer('example', _example_completer, 'start')

