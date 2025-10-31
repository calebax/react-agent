```shell
docker exec -i py-sandbox python -c "print('hello')"
```

```bash
docker exec -i py-sandbox python -c "import pandas; print(pandas.__version__)"
```

```bash
docker exec -i py-sandbox python - <<'PYCODE'
import pandas as pd, json
df = pd.read_excel('data/3466-split-sub.xlsx', sheet_name=0)
result = {"rows": int(df.shape[0]), "columns": int(df.shape[1])}
print(json.dumps(result, ensure_ascii=False))
PYCODE
```

```bash
docker exec -i py-sandbox python - <<'PYCODE'
import os, json
files = os.listdir('.')
print(json.dumps(files, ensure_ascii=False, indent=2))
PYCODE
```

## 校验

```bash
docker exec -i py-sandbox python check_syntax.py <<'PYCODE'
for i in range(3):
    print(i)
PYCODE
```
