import sys

def check_syntax(code: str) -> int:
    """
    校验 Python 代码语法是否正确。
    从 stdin 或文件读取源码，仅编译不执行。
    """
    try:
        compile(code, "<generated_code>", "exec")
        print(0)
        return 0
    except SyntaxError as e:
        print(f"❌ SyntaxError: {e}", file=sys.stderr)
        return 1

if __name__ == "__main__":
    code = sys.stdin.read()
    sys.exit(check_syntax(code))
